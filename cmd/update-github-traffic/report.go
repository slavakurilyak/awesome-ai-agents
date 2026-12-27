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
