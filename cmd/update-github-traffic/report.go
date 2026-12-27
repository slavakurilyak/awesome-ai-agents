package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type history struct {
	daily  map[string]map[string]point
	latest snapshot
}

func (h *history) merge(s snapshot) error {
	if h.daily == nil {
		panic("missing daily index")
	}
	if s.Repository != source {
		return fmt.Errorf("unexpected source %q", s.Repository)
	}
	if s.Captured.IsZero() {
		return fmt.Errorf("missing capture time")
	}
	if s.Captured.Before(h.latest.Captured) {
		panic("unordered history")
	}
	for _, key := range []string{"views", "clones", "popular/paths", "popular/referrers"} {
		raw := s.Data[key]
		if err := validate(key, raw); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if strings.Contains(key, "/") {
			continue
		}
		var data struct{ Views, Clones []point }
		if err := json.Unmarshal(raw, &data); err != nil {
			return err
		}
		rows := data.Views
		if key == "clones" {
			rows = data.Clones
		}
		for _, p := range rows {
			day := p.Timestamp.UTC().Format(time.DateOnly)
			if day >= s.Captured.UTC().Format(time.DateOnly) {
				continue
			}
			if h.daily[day] == nil {
				h.daily[day] = map[string]point{}
			}
			// Overlapping windows revise a day's counts. Keep only the newest observation.
			h.daily[day][key] = p
		}
	}
	h.latest = s
	return nil
}

func report(dir, out string) error {
	if dir == "" {
		panic("empty history directory")
	}
	if out == "" {
		panic("empty report path")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("empty history")
	}
	h := history{daily: make(map[string]map[string]point)}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		var s snapshot
		if err := json.Unmarshal(raw, &s); err != nil {
			return err
		}
		if filepath.Base(name) != s.Captured.UTC().Format(time.DateOnly)+".json" {
			return fmt.Errorf("capture date mismatch in %s", name)
		}
		if err := h.merge(s); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	var b strings.Builder
	date := h.latest.Captured.UTC().Format(time.DateOnly)
	fmt.Fprintf(&b, "# Awesome AI Agents audience\n\n[GitHub traffic snapshot](analytics/history/%s.json) collected %s UTC.\n\n", date, date)
	b.WriteString("## Latest 14-day window\n\n| Metric | Total | Unique |\n| --- | ---: | ---: |\n")
	for _, key := range []string{"views", "clones"} {
		var p point
		if err := json.Unmarshal(h.latest.Data[key], &p); err != nil {
			return err
		}
		fmt.Fprintf(&b, "| %s | %d | %d |\n", key, *p.Count, *p.Uniques)
	}
	b.WriteString("\nGitHub reports unique visitors and cloners for this window. Returning visitors can appear on multiple days. Daily uniques cannot establish monthly or annual reach.\n")
	if err := activitySummary(&b, filepath.Join(filepath.Dir(dir), "activity.json")); err != nil {
		return err
	}
	h.months(&b)
	b.WriteString("\n[Daily snapshots](analytics/history/) include GitHub’s top paths and referrers for each rolling window. These rankings overlap. Clones may include automation.\n")
	return os.WriteFile(out, []byte(b.String()), 0644)
}

func (h history) months(b *strings.Builder) {
	if b == nil {
		panic("missing report")
	}
	if h.daily == nil {
		panic("missing daily data")
	}
	type totals struct{ days, views, clones int }
	values := map[string]totals{}
	var months []string
	for day, pair := range h.daily {
		if len(pair) != 2 {
			continue
		}
		m := day[:7]
		t, ok := values[m]
		if !ok {
			months = append(months, m)
		}
		t.days++
		t.views += *pair["views"].Count
		t.clones += *pair["clones"].Count
		values[m] = t
	}
	sort.Sort(sort.Reverse(sort.StringSlice(months)))
	b.WriteString("\n## Monthly traffic\n\nOnly completed UTC dates with both metrics count. Partial months show observed totals only.\n\n| Month | Days covered | Views | Clones |\n| --- | ---: | ---: | ---: |\n")
	for _, m := range months {
		t := values[m]
		fmt.Fprintf(b, "| %s | %d | %d | %d |\n", m, t.days, t.views, t.clones)
	}
}

func activitySummary(b *strings.Builder, path string) error {
	if b == nil {
		panic("missing audience report")
	}
	if path == "" {
		panic("missing activity file path")
	}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var data struct {
		Date   string `json:"as_of_utc"`
		Recent struct {
			Authors   int            `json:"authors"`
			Issues    int            `json:"issues_opened"`
			PRs       int            `json:"prs_opened"`
			Merged    int            `json:"prs_merged"`
			Accepted  int            `json:"projects_accepted"`
			AI        int            `json:"ai_used"`
			NoAI      int            `json:"no_ai"`
			Harnesses map[string]int `json:"harnesses"`
			Models    map[string]int `json:"models"`
		} `json:"last_30_days"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}
	if _, err := time.Parse(time.DateOnly, data.Date); err != nil {
		return err
	}
	r := data.Recent
	n := r.Issues + r.PRs
	complete := r.AI + r.NoAI
	if complete > n {
		return fmt.Errorf("disclosure count exceeds submissions")
	}
	fmt.Fprintf(b, "\n## Developer activity · 30 days through %s UTC\n\n", data.Date)
	fmt.Fprintf(b, "%d distinct user accounts contributed. GitHub recorded %d new issues, %d new pull requests and %d merges. The catalog accepted %d projects.\n\n", r.Authors, r.Issues, r.PRs, r.Merged, r.Accepted)
	if complete > 0 {
		fmt.Fprintf(b, "%d of %d submissions included complete AI disclosures (%.1f%% coverage). Of those, %d reported AI assistance with the submission.\n\n", complete, n, 100*float64(complete)/float64(n), r.AI)
	}
	if r.AI > 0 {
		fmt.Fprintf(b, "The most frequently reported harnesses were %s. The most frequently reported named models were %s. Counts are submissions, and a submission can list multiple tools.\n\n", leaders(r.Harnesses), leaders(r.Models))
	}
	b.WriteString("[Explore harnesses, models, combinations and monthly trends](analytics/ACTIVITY.md)\n")
	return nil
}

func leaders(counts map[string]int) string {
	var labels []string
	for k, n := range counts {
		hidden := k == "Other" || k == "Not shown" || strings.Contains(k, "unspecified")
		if hidden {
			continue
		}
		if n < 1 {
			panic("nonpositive ranking count")
		}
		labels = append(labels, k)
	}
	sort.Slice(labels, func(i, j int) bool {
		a, b := labels[i], labels[j]
		if counts[a] == counts[b] {
			return a < b
		}
		return counts[a] > counts[b]
	})
	if len(labels) == 0 {
		return "none identified"
	}
	var entries []string
	for _, label := range labels[:min(3, len(labels))] {
		if label == "" {
			panic("empty ranking label")
		}
		entries = append(entries, fmt.Sprintf("%s (%d)", label, counts[label]))
	}
	return strings.Join(entries, ", ")
}
