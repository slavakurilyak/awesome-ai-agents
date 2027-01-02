package main

import (
	"fmt"
	"sort"
	"strings"
)

func hours(p *period) string {
	if p.Median == nil {
		return "n/a"
	}
	if *p.Median < 1.0/60 {
		return fmt.Sprintf("%.0f s", *p.Median*3600)
	}
	if *p.Median < 1 {
		return fmt.Sprintf("%.1f min", *p.Median*60)
	}
	return fmt.Sprintf("%.1f h", *p.Median)
}

func (a activityData) markdown() string {
	if a.All == nil {
		panic("missing lifetime activity")
	}
	if a.Recent == nil {
		panic("missing recent activity")
	}
	var b strings.Builder
	r, t := a.Recent, a.All
	fmt.Fprintf(&b, "# Developer activity and AI adoption\n\nThrough %s UTC · [Download data](activity.json) · [Audience report](../SPONSORS.md) · [Methodology](README.md#developer-activity)\n\n", a.Date)
	fmt.Fprintf(&b, "In the last 30 days, %d distinct user accounts contributed. GitHub recorded %d issues and %d pull requests opened, and the catalog accepted %d projects.\n\n", r.Authors, r.Issues, r.PRs, r.Accepted)
	b.WriteString("## Participation\n\n| Metric | Last 30 days | All time |\n| --- | ---: | ---: |\n")
	row := func(label string, x, y int) { fmt.Fprintf(&b, "| %s | %d | %d |\n", label, x, y) }
	row("Pull requests opened", r.PRs, t.PRs)
	row("Pull requests merged", r.Merged, t.Merged)
	row("Issues opened", r.Issues, t.Issues)
	row("Issues closed", r.Closed, t.Closed)
	row("Projects accepted", r.Accepted, t.Accepted)
	row("Issues leading to accepted projects", r.FromIssues, t.FromIssues)
	row("Distinct authors", r.Authors, t.Authors)
	fmt.Fprintf(&b, "| First-time authors | %d | n/a |\n| Returning authors | %d | n/a |\n", r.First, r.Returning)
	row("Authors with multiple submissions", r.Repeat, t.Repeat)
	fmt.Fprintf(&b, "| Median time to merge | %s | %s |\n", hours(r), hours(t))
	b.WriteString("\nFirst-time authors made their first submission during the period. Returning authors had already submitted before it began. See monthly cohorts below.\n\n## AI disclosure coverage\n\n")
	fmt.Fprintf(&b, "Of %d issues and PRs opened in the last 30 days, %d had complete responses. These self-reports describe submission preparation. They cannot establish usage in the projects themselves or overall market share.\n\n", r.PRs+r.Issues, r.AI+r.NoAI)
	b.WriteString("| Response | Last 30 days | All time |\n| --- | ---: | ---: |\n")
	row("Complete, AI used", r.AI, t.AI)
	row("Complete, no AI used", r.NoAI, t.NoAI)
	row("Incomplete", r.Incomplete, t.Incomplete)
	row("Needs review", r.NeedsReview, t.NeedsReview)
	row("Missing disclosure", r.Missing, t.Missing)
	b.WriteString("\n## Tools used to prepare submissions\n\nEach complete AI-assisted response counts once per distinct label in each table. Multiple selections are possible. Other includes unrecognized or combined labels. Not shown means the contributor explicitly reported a hidden model.\n")
	ranking(&b, "Harnesses", r.Harness, t.Harness)
	ranking(&b, "Model families", r.Families, t.Families)
	ranking(&b, "Models", r.Models, t.Models)
	ranking(&b, "Harness and model combinations", r.Pairs, t.Pairs)
	a.timeline(&b)
	return b.String()
}

func ranking(b *strings.Builder, title string, r, t map[string]int) {
	if title == "" {
		panic("missing ranking title")
	}
	if t == nil {
		panic("missing ranking data")
	}
	var keys []string
	for k := range t {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		x, y := keys[i], keys[j]
		if r[x] != r[y] {
			return r[x] > r[y]
		}
		if t[x] != t[y] {
			return t[x] > t[y]
		}
		return x < y
	})
	fmt.Fprintf(b, "\n### %s\n\n| Label | Last 30 days | All time |\n| --- | ---: | ---: |\n", title)
	for _, k := range keys {
		fmt.Fprintf(b, "| %s | %d | %d |\n", k, r[k], t[k])
	}
}

func (a activityData) timeline(b *strings.Builder) {
	if b == nil {
		panic("missing report")
	}
	if a.Months == nil {
		panic("missing months")
	}
	var months []string
	for m := range a.Months {
		months = append(months, m)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(months)))
	b.WriteString("\n## Monthly activity\n\nCurrent month is partial. Months with no recorded events are omitted. [Monthly JSON](activity.json) includes the complete tool and model breakdowns.\n\n| UTC | PRs | Merged | Issues | Closed | Projects | New authors | Returning | AI used | Complete |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, m := range months {
		p := a.Months[m]
		fmt.Fprintf(b, "| %s | %d | %d | %d | %d | %d | %d | %d | %d | %d |\n", m, p.PRs, p.Merged, p.Issues, p.Closed, p.Accepted, p.First, p.Returning, p.AI, p.AI+p.NoAI)
	}
}
