package main

import (
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	"awesome-ai-agents/internal/projectdata"
)

type repositoryActivity struct {
	Start string `json:"start"`
	Days  []int  `json:"days"`
}

type activityArchive struct {
	Through      string                        `json:"through"`
	Repositories map[string]repositoryActivity `json:"repositories"`
}

// activityIndex keeps historical created-star counts apart from snapshot totals.
type activityIndex map[string]map[string]int

func indexActivity(archive activityArchive, history projectdata.History) (activityIndex, error) {
	out := make(activityIndex)
	for repo, series := range archive.Repositories {
		start, err := time.Parse(time.DateOnly, series.Start)
		if err != nil {
			return nil, fmt.Errorf("invalid activity start for %s: %w", repo, err)
		}
		repo = strings.ToLower(repo)
		out[repo] = make(map[string]int, len(series.Days))
		for i, count := range series.Days {
			if count < 0 {
				return nil, fmt.Errorf("negative activity count for %s", repo)
			}
			out[repo][start.AddDate(0, 0, i).Format(time.DateOnly)] = count
		}
	}
	for day, repos := range history.GitHubStarsCreated {
		for repo, count := range repos {
			repo = strings.ToLower(repo)
			if out[repo] == nil {
				out[repo] = make(map[string]int)
			}
			if _, exists := out[repo][day]; !exists || day > archive.Through {
				out[repo][day] = count
			}
		}
	}
	return out, nil
}

func latestSnapshot(history projectdata.History) (time.Time, error) {
	var latest string
	for _, row := range history.Snapshots {
		if row.SourceURL == "" && row.Status == "active" && row.Date > latest {
			latest = row.Date
		}
	}
	return time.Parse(time.DateOnly, latest)
}

func activityTotal(activity activityIndex, repo string, end time.Time, days int) (int, bool) {
	total := 0
	for i := 0; i < days; i++ {
		value, ok := activity[repo][end.AddDate(0, 0, -i).Format(time.DateOnly)]
		if !ok {
			return 0, false
		}
		total += value
	}
	return total, true
}

func renderActivityRanking(data projectdata.Data, activity activityIndex, top []item, end time.Time, days int) string {
	if end.IsZero() {
		return "<p><em>No star activity is available yet.</em></p>"
	}
	type result struct {
		project projectdata.Project
		count   int
	}
	excluded := make(map[string]bool)
	for _, entry := range top {
		excluded[repoKey(github(entry.Project).SourceURL)] = true
	}
	var leaders []result
	eligible, covered := 0, 0
	for _, project := range data.Agents {
		source := github(project)
		if source == nil || stars(project) < 100 {
			continue
		}
		key := repoKey(source.SourceURL)
		if excluded[key] {
			continue
		}
		excluded[key] = true
		eligible++
		count, ok := activityTotal(activity, key, end, days)
		if !ok {
			continue
		}
		covered++
		if count > 0 {
			leaders = append(leaders, result{project, count})
		}
	}
	sort.SliceStable(leaders, func(i, j int) bool { return leaders[i].count > leaders[j].count })
	var out strings.Builder
	fmt.Fprintf(&out, "<p><em>Measured for %d of %d eligible repositories through %s.</em></p>\n", covered, eligible, end.Format(time.DateOnly))
	if len(leaders) == 0 {
		return out.String() + "<p><em>No positive activity recorded for this period.</em></p>"
	}
	out.WriteString("<ol>\n")
	for _, entry := range leaders[:min(10, len(leaders))] {
		source := github(entry.project)
		fmt.Fprintf(&out, "<li><a href=\"%s\"><strong>%s</strong></a> · %s stars created", html.EscapeString(source.SourceURL), html.EscapeString(entry.project.Project), comma(entry.count))
		if entry.project.ProjectDescription != nil {
			fmt.Fprintf(&out, "<br>%s", html.EscapeString(*entry.project.ProjectDescription))
		}
		out.WriteString("</li>\n")
	}
	out.WriteString("</ol>")
	return out.String()
}

// sparkline summarizes up to 12 complete 30-day periods.
func sparkline(activity activityIndex, repo string, end time.Time) (string, int) {
	if end.IsZero() {
		return "", 0
	}
	var values []int
	maximum := 0
	for i := 0; i < 12; i++ {
		total, ok := activityTotal(activity, repo, end.AddDate(0, 0, -i*30), 30)
		if !ok {
			break
		}
		values = append(values, total)
		maximum = max(maximum, total)
	}
	if len(values) < 2 {
		return "", 0
	}
	glyphs := []rune("▁▂▃▄▅▆▇█")
	var chart strings.Builder
	for i := len(values) - 1; i >= 0; i-- {
		value := values[i]
		level := 0
		if maximum > 0 {
			level = value * 7 / maximum
		}
		chart.WriteRune(glyphs[level])
	}
	return chart.String(), len(values)
}
