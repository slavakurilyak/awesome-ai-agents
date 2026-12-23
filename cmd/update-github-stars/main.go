package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"awesome-ai-agents/internal/projectdata"
)

var repoPattern = regexp.MustCompile(`(?i)^https?://(?:www\.)?github\.com/([^/]+)/([^/#?]+)`)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}
func run() error {
	check := flag.Bool("check", false, "check today's saved snapshot without making requests")
	retry := flag.Bool("retry-missing", false, "retry missing snapshots today and recover recent gaps in star activity")
	flag.Parse()
	if flag.NArg() != 0 || (*check && *retry) {
		return fmt.Errorf("use either --check or --retry-missing")
	}
	return refresh(projectdata.Root(), *check, *retry, &http.Client{Timeout: 30 * time.Second})
}

func refresh(root string, check, retry bool, client *http.Client) error {
	lockPath, err := exec.Command("git", "-C", root, "rev-parse", "--git-path", "star-snapshot.lock").Output()
	if err != nil {
		return fmt.Errorf("locate snapshot lock: %w", err)
	}
	lockName := strings.TrimSpace(string(lockPath))
	if !filepath.IsAbs(lockName) {
		lockName = filepath.Join(root, lockName)
	}
	lock, err := os.OpenFile(lockName, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	dataPath := root + "/awesome-agents.json"
	histPath := root + "/github-stars-history.json"
	var data projectdata.Data
	if e := projectdata.ReadJSON(dataPath, &data); e != nil {
		return e
	}
	history := projectdata.History{Snapshots: []projectdata.HistoryRow{}}
	if e := projectdata.ReadJSON(histPath, &history); e != nil && !os.IsNotExist(e) {
		return e
	}
	today := time.Now().UTC().Format("2006-01-02")
	repos := map[string][]*projectdata.Source{}
	for i := range data.Agents {
		for j := range data.Agents[i].Sources {
			s := &data.Agents[i].Sources[j]
			if s.Source != "github" {
				continue
			}
			m := repoPattern.FindStringSubmatch(s.SourceURL)
			if len(m) < 3 {
				return fmt.Errorf("invalid GitHub repository URL for %s", data.Agents[i].Project)
			}
			repo := strings.ToLower(m[1] + "/" + strings.TrimSuffix(m[2], ".git"))
			repos[repo] = append(repos[repo], s)
		}
	}
	keys := make([]string, 0, len(repos))
	for k := range repos {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return fmt.Errorf("no GitHub repositories found in catalog")
	}
	completed := completedToday(repos, history, today)
	if check {
		fmt.Printf("Snapshot date: %s; expected: %d; completed: %d; missing: %d\n", today, len(keys), len(completed), len(keys)-len(completed))
		for _, key := range keys {
			if !completed[key] {
				fmt.Printf("MISSING %s\n", key)
			} else if repos[key][0].RepositoryStatus == "not_found" || repos[key][0].RepositoryStatus == "archived" {
				fmt.Printf("REVIEW %s: %s\n", key, repos[key][0].RepositoryStatus)
			}
		}
		if len(completed) != len(keys) {
			return fmt.Errorf("snapshot is incomplete")
		}
		if gaps := activityGaps(history, today, keys); len(gaps) > 0 {
			fmt.Printf("Star activity gaps for %d repositories. Run --retry-missing to recover them.\n", len(gaps))
		}
		return nil
	}
	if retry && len(completed) == len(keys) {
		fmt.Printf("Snapshot date: %s; completed: %d; missing: 0\n", today, len(completed))
		return recoverActivity(client, root, histPath, history, today, keys)
	}
	failures := 0
	for _, key := range keys {
		if retry && completed[key] {
			continue
		}
		if time.Now().UTC().Format("2006-01-02") != today {
			return fmt.Errorf("UTC date changed during refresh; run again for the new day")
		}
		resp, e := getGitHub(client, root, key)
		if e == errRateLimit {
			return e
		}
		if e != nil {
			failures++
			setFailure(repos[key], "check_failed", fmt.Sprintf("GitHub API request failed: %v; retry next run.", e))
			for _, s := range repos[key] {
				s.RepositoryCheckedAt = time.Now().UTC().Format("2006-01-02T15:04:05Z")
			}
			fmt.Fprintf(os.Stderr, "WARN %s: %v\n", key, e)
			if err := saveSnapshot(dataPath, histPath, data, history); err != nil {
				return err
			}
			continue
		}
		checked := time.Now().UTC().Format(time.RFC3339Nano)
		if resp.StatusCode == 200 {
			var gh struct {
				Stars    *int   `json:"stargazers_count"`
				Archived *bool  `json:"archived"`
				FullName string `json:"full_name"`
				Owner    struct {
					Login   string `json:"login"`
					HTMLURL string `json:"html_url"`
				} `json:"owner"`
			}
			e = json.NewDecoder(resp.Body).Decode(&gh)
			resp.Body.Close()
			if e == nil && (gh.Stars == nil || *gh.Stars < 0 || gh.Archived == nil) {
				e = fmt.Errorf("missing or invalid star count or archive status")
			}
			if e != nil {
				failures++
				setFailure(repos[key], "check_failed", "GitHub returned invalid repository metadata; retry next run.")
				for _, s := range repos[key] {
					s.RepositoryCheckedAt = checked
				}
				fmt.Fprintf(os.Stderr, "WARN %s: invalid GitHub response: %v\n", key, e)
				if err := saveSnapshot(dataPath, histPath, data, history); err != nil {
					return err
				}
				continue
			}
			status := "active"
			if *gh.Archived {
				status = "archived"
			}
			for _, s := range repos[key] {
				n := *gh.Stars
				s.Stars = &n
				s.StarsLastUpdated = &checked
				s.RepositoryCheckedAt = checked
				s.RepositoryStatus = status
				s.RepositoryStatusDetail = ""
				if gh.Owner.Login != "" {
					s.RepositoryOwner = gh.Owner.Login
					s.RepositoryOwnerURL = gh.Owner.HTMLURL
				} else if gh.FullName != "" {
					s.RepositoryOwner = strings.SplitN(gh.FullName, "/", 2)[0]
					s.RepositoryOwnerURL = "https://github.com/" + s.RepositoryOwner
				}
			}
			n := *gh.Stars
			upsertSnapshot(&history, projectdata.HistoryRow{Repository: key, Date: checked[:10], Stars: &n, Status: status, ObservedAt: checked})
		} else if resp.StatusCode == 404 {
			resp.Body.Close()
			setFailure(repos[key], "not_found", "GitHub returned 404; repository may be deleted, private, or renamed.")
			for _, s := range repos[key] {
				s.RepositoryCheckedAt = checked
			}
			upsertSnapshot(&history, projectdata.HistoryRow{Repository: key, Date: checked[:10], Status: "not_found", ObservedAt: checked})
		} else {
			code := resp.StatusCode
			resp.Body.Close()
			failures++
			setFailure(repos[key], "check_failed", fmt.Sprintf("GitHub API returned HTTP %d; retry next run.", code))
			for _, s := range repos[key] {
				s.RepositoryCheckedAt = checked
			}
			fmt.Fprintf(os.Stderr, "WARN %s: HTTP %d\n", key, code)
		}
		if err := saveSnapshot(dataPath, histPath, data, history); err != nil {
			return err
		}
	}
	sort.Slice(history.Snapshots, func(i, j int) bool {
		a, b := history.Snapshots[i], history.Snapshots[j]
		if strings.ToLower(a.Repository) != strings.ToLower(b.Repository) {
			return strings.ToLower(a.Repository) < strings.ToLower(b.Repository)
		}
		return a.Date < b.Date
	})
	if err := saveSnapshot(dataPath, histPath, data, history); err != nil {
		return err
	}
	if time.Now().UTC().Format("2006-01-02") != today {
		return fmt.Errorf("UTC date changed during refresh; run again for the new day")
	}
	fmt.Printf("Snapshot date: %s; repositories checked: %d; API failures: %d\n", today, len(repos), failures)
	if failures > 0 {
		return fmt.Errorf("%d repository checks failed", failures)
	}
	return recoverActivity(client, root, histPath, history, today, keys)
}

func getGitHub(client *http.Client, root, path string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/"+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if token := projectdata.GitHubToken(root); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return doWithRateLimit(client, req, time.Sleep)
}

func setFailure(sources []*projectdata.Source, status, detail string) {
	for _, s := range sources {
		s.RepositoryStatus = status
		s.RepositoryStatusDetail = detail
	}
}

func upsertSnapshot(history *projectdata.History, row projectdata.HistoryRow) {
	for i := range history.Snapshots {
		if strings.EqualFold(history.Snapshots[i].Repository, row.Repository) && history.Snapshots[i].Date == row.Date {
			history.Snapshots[i] = row
			return
		}
	}
	history.Snapshots = append(history.Snapshots, row)
}

// A saved row and matching source metadata together establish a completed check.
// This also supports daily records written before observation timestamps existed.
func completedToday(repos map[string][]*projectdata.Source, history projectdata.History, day string) map[string]bool {
	rows := make(map[string]projectdata.HistoryRow)
	for _, row := range history.Snapshots {
		if row.Date == day && row.SourceURL == "" {
			rows[strings.ToLower(row.Repository)] = row
		}
	}
	done := make(map[string]bool)
	for key, sources := range repos {
		row, ok := rows[key]
		if !ok || (row.Status != "active" && row.Status != "archived" && row.Status != "not_found") {
			continue
		}
		if row.Status != "not_found" && row.Stars == nil {
			continue
		}
		valid := true
		for _, source := range sources {
			checked, err := time.Parse(time.RFC3339, source.RepositoryCheckedAt)
			if err != nil || checked.UTC().Format("2006-01-02") != day || source.RepositoryStatus != row.Status {
				valid = false
				break
			}
			if row.ObservedAt != "" {
				observed, err := time.Parse(time.RFC3339, row.ObservedAt)
				if err != nil || !observed.Equal(checked) {
					valid = false
					break
				}
			}
			if row.Stars != nil && (source.Stars == nil || *source.Stars != *row.Stars) {
				valid = false
				break
			}
			if row.Stars != nil {
				if source.StarsLastUpdated == nil {
					valid = false
					break
				}
				updated, err := time.Parse(time.RFC3339, *source.StarsLastUpdated)
				if err != nil || updated.UTC().Format("2006-01-02") != day {
					valid = false
					break
				}
			}
		}
		if valid {
			done[key] = true
		}
	}
	return done
}

func saveSnapshot(dataPath, historyPath string, data projectdata.Data, history projectdata.History) error {
	// The observation timestamp exposes an interrupted metadata write on retry.
	if err := atomicJSON(historyPath, history); err != nil {
		return err
	}
	return atomicJSON(dataPath, data)
}

func atomicJSON(path string, value any) error {
	content, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	content = append(content, '\n')
	file, err := os.CreateTemp(filepath.Dir(path), ".star-snapshot-*")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err = file.Chmod(0644); err == nil {
		_, err = file.Write(content)
	}
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(name, path)
}
