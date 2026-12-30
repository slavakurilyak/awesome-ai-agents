package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const activityRepo = "slavakurilyak/awesome-ai-agents"
const webRoot = "https://github.com/" + activityRepo + "/"

type ticket struct {
	Number  int
	URL     string `json:"html_url"`
	Body    string
	Created time.Time  `json:"created_at"`
	Closed  *time.Time `json:"closed_at"`
	PR      *struct {
		Merged *time.Time `json:"merged_at"`
	} `json:"pull_request"`
	User struct {
		ID   int64
		Type string
	}
}

type period struct {
	Issues         int            `json:"issues_opened"`
	Closed         int            `json:"issues_closed"`
	PRs            int            `json:"prs_opened"`
	Merged         int            `json:"prs_merged"`
	Accepted       int            `json:"projects_accepted"`
	FromIssues     int            `json:"accepted_issues"`
	Authors        int            `json:"authors"`
	First          int            `json:"first_time"`
	Repeat         int            `json:"repeat_authors"`
	Returning      int            `json:"returning"`
	Median         *float64       `json:"median_merge_hours"`
	AI             int            `json:"ai_used"`
	NoAI           int            `json:"no_ai"`
	NeedsReview    int            `json:"needs_review"`
	Incomplete     int            `json:"incomplete"`
	Missing        int            `json:"missing"`
	Harness        map[string]int `json:"harnesses"`
	Models         map[string]int `json:"models"`
	Families       map[string]int `json:"families"`
	Pairs          map[string]int `json:"pairs"`
	users          map[int64]int
	durations      []float64
	acceptedIssues map[string]bool
}
type activityData struct {
	Date   string             `json:"as_of_utc"`
	Recent *period            `json:"last_30_days"`
	All    *period            `json:"all_time"`
	Months map[string]*period `json:"months"`
}

func newPeriod() *period {
	return &period{users: map[int64]int{}, acceptedIssues: map[string]bool{}, Harness: map[string]int{}, Models: map[string]int{}, Families: map[string]int{}, Pairs: map[string]int{}}
}

// Open, close, merge and acceptance are separate events, possibly months apart.
func (a *activityData) record(at time.Time, apply func(*period)) {
	if at.IsZero() {
		panic("undated event")
	}
	if apply == nil {
		panic("missing event")
	}
	day := at.UTC()
	month := day.Format("2006-01")
	if a.Months[month] == nil {
		a.Months[month] = newPeriod()
	}
	apply(a.All)
	apply(a.Months[month])
	if day.AddDate(0, 0, 29).Format(time.DateOnly) >= a.Date {
		apply(a.Recent)
	}
}

func (p *period) finish() {
	if p.First > len(p.users) {
		panic("new author count exceeds authors")
	}
	if len(p.durations) != p.Merged {
		panic("missing merge durations")
	}
	p.Authors = len(p.users)
	p.Repeat = 0
	for _, count := range p.users {
		if count > 1 {
			p.Repeat++
		}
	}
	p.Returning = p.Authors - p.First
	p.FromIssues = len(p.acceptedIssues)
	if n := len(p.durations); n > 0 {
		sort.Float64s(p.durations)
		median := (p.durations[(n-1)/2] + p.durations[n/2]) / 2
		p.Median = &median
	}
}

func (a *activityData) add(t ticket, first bool) {
	if t.Number <= 0 {
		panic("invalid issue number")
	}
	if t.Created.IsZero() {
		panic("missing creation date")
	}
	disclosure := assessSubmissionDisclosure(t.Body)
	a.record(t.Created, func(p *period) {
		if t.PR != nil {
			p.PRs++
		} else {
			p.Issues++
		}
		if t.User.ID > 0 {
			if t.User.Type == "User" {
				p.users[t.User.ID]++
				if first {
					p.First++
				}
			}
		}
		p.countDisclosure(disclosure)
	})
	if t.PR == nil {
		if t.Closed != nil {
			a.record(*t.Closed, func(p *period) { p.Closed++ })
		}
		return
	}
	if at := t.PR.Merged; at != nil {
		a.record(*at, func(p *period) { p.Merged++; p.durations = append(p.durations, at.Sub(t.Created).Hours()) })
	}
}

func analyze(pages [][]ticket, now time.Time) (activityData, map[string]time.Time, error) {
	if now.IsZero() {
		panic("missing as-of time")
	}
	if now.Location() != time.UTC {
		panic("use UTC")
	}
	a := activityData{now.Format(time.DateOnly), newPeriod(), newPeriod(), map[string]*period{}}
	merges := map[string]time.Time{}
	seen := map[int]bool{}
	users := map[int64]bool{}
	var last time.Time
	for i, page := range pages {
		short := i < len(pages)-1 && len(page) != 100
		if short {
			return a, nil, fmt.Errorf("short page %d", i+1)
		}
		for _, t := range page {
			kind := "issues"
			if t.PR != nil {
				kind = "pull"
			}
			invalid := t.Number <= 0 || seen[t.Number] || t.Created.IsZero() || t.Created.Before(last) || t.Created.After(now)
			if invalid {
				return a, nil, fmt.Errorf("invalid or duplicate record #%d", t.Number)
			}
			if t.URL != fmt.Sprintf("%s%s/%d", webRoot, kind, t.Number) {
				return a, nil, fmt.Errorf("unexpected URL #%d", t.Number)
			}
			last = t.Created
			seen[t.Number] = true
			if t.PR != nil {
				if m := t.PR.Merged; m != nil {
					bad := m.Before(t.Created) || m.After(now)
					if bad {
						return a, nil, fmt.Errorf("invalid merge date #%d", t.Number)
					}
					merges[t.URL] = *m
				}
			}
			a.add(t, !users[t.User.ID])
			users[t.User.ID] = true
		}
	}
	if len(seen) == 0 {
		return a, nil, fmt.Errorf("empty repository inventory")
	}
	return a, merges, nil
}

var commitID = regexp.MustCompile("^[0-9a-f]{40}$")

func (a *activityData) accept(root string, merges map[string]time.Time) error {
	if merges == nil {
		panic("missing merge index")
	}
	if root == "" {
		panic("missing project root")
	}
	var ledger struct {
		Projects []struct {
			ID      string `json:"project_id"`
			Credits []struct {
				Evidence   string `json:"evidence_url"`
				Acceptance string `json:"acceptance_url"`
				Status     string
			} `json:"submitted_by"`
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "contributions.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &ledger); err != nil {
		return err
	}
	for _, project := range ledger.Projects {
		var earliest time.Time
		for _, credit := range project.Credits {
			if credit.Status != "accepted_submission" {
				continue
			}
			url := credit.Acceptance
			at, ok := merges[url]
			if !ok {
				sha := strings.TrimPrefix(url, webRoot+"commit/")
				if !commitID.MatchString(sha) {
					return fmt.Errorf("unverified acceptance for %s", project.ID)
				}
				out, err := exec.Command("gh", "api", "repos/"+activityRepo+"/commits/"+sha, "--jq", ".commit.committer.date").Output()
				if err != nil {
					return fmt.Errorf("commit date: %w", err)
				}
				at, err = time.Parse(time.RFC3339, strings.TrimSpace(string(out)))
				if err != nil {
					return err
				}
				merges[url] = at
			}
			if strings.HasPrefix(credit.Evidence, webRoot+"issues/") {
				a.record(at, func(p *period) { p.acceptedIssues[credit.Evidence] = true })
			}
			earlier := earliest.IsZero() || at.Before(earliest)
			if earlier {
				earliest = at
			}
		}
		if !earliest.IsZero() {
			a.record(earliest, func(p *period) { p.Accepted++ })
		}
	}
	return nil
}

func activityReport(root string, input io.Reader, now time.Time) error {
	if input == nil {
		panic("missing GitHub inventory")
	}
	if root == "" {
		panic("missing root")
	}
	var pages [][]ticket
	if err := json.NewDecoder(input).Decode(&pages); err != nil {
		return err
	}
	a, merges, err := analyze(pages, now)
	if err != nil {
		return err
	}
	if err := verifyInventory(a.All); err != nil {
		return err
	}
	if err := a.accept(root, merges); err != nil {
		return err
	}
	a.All.finish()
	a.Recent.finish()
	for _, p := range a.Months {
		p.finish()
	}
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "analytics")
	if err := os.WriteFile(filepath.Join(dir, "activity.json"), append(data, '\n'), 0644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "ACTIVITY.md"), []byte(a.markdown()), 0644)
}

// Reject incomplete pagination or an inventory that changed during collection.
func verifyInventory(p *period) error {
	if p == nil {
		panic("missing activity totals")
	}
	if p.Merged != len(p.durations) {
		panic("missing merge events")
	}
	const query = `{repository(owner:"slavakurilyak",name:"awesome-ai-agents"){issues{totalCount} closed:issues(states:CLOSED){totalCount} pullRequests{totalCount} merged:pullRequests(states:MERGED){totalCount}}}`
	raw, err := exec.Command("gh", "api", "graphql", "-f", "query="+query).Output()
	if err != nil {
		return fmt.Errorf("verify GitHub counts: %w", err)
	}
	var response struct {
		Data struct {
			Repository struct{ Issues, Closed, PullRequests, Merged struct{ TotalCount int } }
		}
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return err
	}
	r := response.Data.Repository
	got := [4]int{p.Issues, p.Closed, p.PRs, p.Merged}
	want := [4]int{r.Issues.TotalCount, r.Closed.TotalCount, r.PullRequests.TotalCount, r.Merged.TotalCount}
	if got != want {
		return fmt.Errorf("GitHub inventory changed or incomplete: REST %v GraphQL %v, retry", got, want)
	}
	return nil
}
