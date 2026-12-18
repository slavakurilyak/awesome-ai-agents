package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"awesome-ai-agents/internal/projectdata"
)

// Recover only gaps between actual catalog observations. A new listing has
// no missing days before its first snapshot.
func activityGaps(history projectdata.History, today string, keys []string) map[string][]string {
	first := make(map[string]string)
	observed := make(map[string]map[string]bool)
	for _, row := range history.Snapshots {
		if row.SourceURL != "" || row.Stars == nil || row.Status != "active" {
			continue
		}
		key := strings.ToLower(row.Repository)
		if observed[key] == nil {
			observed[key] = make(map[string]bool)
		}
		observed[key][row.Date] = true
		if first[key] == "" || row.Date < first[key] {
			first[key] = row.Date
		}
	}
	end, _ := time.Parse(time.DateOnly, today)
	gaps := make(map[string][]string)
	for _, key := range keys {
		if !observed[key][today] {
			continue
		}
		for offset := 1; offset <= 30; offset++ {
			day := end.AddDate(0, 0, -offset).Format(time.DateOnly)
			if day <= first[key] {
				break
			}
			_, recovered := history.GitHubStarsCreated[day][key]
			if !recovered {
				gaps[key] = append(gaps[key], day)
			}
		}
	}
	return gaps
}

type starWeek struct {
	Week  int64  `json:"week"`
	Total *int   `json:"total"`
	Days  []*int `json:"days"`
}

func fetchActivity(client *http.Client, root, key string) (map[string]int, error) {
	// Six Sunday-based weeks cover the preceding 30 days, including a partial week.
	resp, err := getGitHub(client, root, key+"/stargazers/history?per_page=6")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var weeks []starWeek
	if err := json.NewDecoder(resp.Body).Decode(&weeks); err != nil {
		return nil, err
	}
	counts := make(map[string]int)
	for _, week := range weeks {
		if week.Week <= 0 || week.Total == nil || len(week.Days) != 7 {
			return nil, fmt.Errorf("invalid star history week")
		}
		// GitHub labels index zero Sunday even if local midnight falls on
		// Saturday UTC. Use calendar labels, never UTC observation timestamps.
		start := time.Unix(week.Week, 0).UTC()
		if start.Weekday() == time.Saturday {
			start = start.AddDate(0, 0, 1)
		}
		if start.Weekday() != time.Sunday {
			return nil, fmt.Errorf("unexpected week start %s", start)
		}
		total := 0
		for i, count := range week.Days {
			day := start.AddDate(0, 0, i).Format(time.DateOnly)
			if _, duplicate := counts[day]; duplicate || count == nil || *count < 0 {
				return nil, fmt.Errorf("invalid star activity for %s", day)
			}
			counts[day] = *count
			total += *count
		}
		if total != *week.Total {
			return nil, fmt.Errorf("inconsistent weekly total for %s", start.Format(time.DateOnly))
		}
	}
	return counts, nil
}

func recoverActivity(client *http.Client, root, path string, history projectdata.History, today string, keys []string) error {
	gaps := activityGaps(history, today, keys)
	if len(gaps) == 0 {
		return nil
	}
	if history.GitHubStarsCreated == nil {
		history.GitHubStarsCreated = make(map[string]map[string]int)
	}
	fmt.Printf("Fetching GitHub star activity for %d repositories\n", len(gaps))
	saved, missing := 0, 0
	for _, key := range keys {
		days := gaps[key]
		if len(days) == 0 {
			continue
		}
		counts, err := fetchActivity(client, root, key)
		if err == errRateLimit {
			return err
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARN %s star history: %v\n", key, err)
			missing += len(days)
			continue
		}
		for _, day := range days {
			count, ok := counts[day]
			if !ok {
				fmt.Fprintf(os.Stderr, "WARN %s: no GitHub star history for %s\n", key, day)
				missing++
				continue
			}
			if history.GitHubStarsCreated[day] == nil {
				history.GitHubStarsCreated[day] = make(map[string]int)
			}
			history.GitHubStarsCreated[day][key] = count
			saved++
		}
		if err := atomicJSON(path, history); err != nil {
			return err
		}
	}
	fmt.Printf("GitHub daily star activity recovered: %d; missing: %d\n", saved, missing)
	if missing > 0 {
		return fmt.Errorf("star activity incomplete; run --retry-missing to resume")
	}
	return nil
}
