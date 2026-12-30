package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestActivityCohorts(t *testing.T) {
	const input = `[[
 {"number":1,"html_url":"https://github.com/slavakurilyak/awesome-ai-agents/issues/1","created_at":"2026-01-31T23:59:59Z","closed_at":"2026-02-02T00:00:00Z","user":{"id":1,"type":"User"}},
 {"number":2,"html_url":"https://github.com/slavakurilyak/awesome-ai-agents/pull/2","created_at":"2026-02-01T00:00:00Z","closed_at":"2026-02-01T02:00:00Z","pull_request":{"merged_at":"2026-02-01T02:00:00Z"},"user":{"id":1,"type":"User"}},
 {"number":3,"html_url":"https://github.com/slavakurilyak/awesome-ai-agents/pull/3","created_at":"2026-02-28T22:00:00Z","closed_at":"2026-03-01T02:00:00Z","pull_request":{"merged_at":"2026-03-01T02:00:00Z"},"user":{"id":2,"type":"User"}},
 {"number":4,"html_url":"https://github.com/slavakurilyak/awesome-ai-agents/pull/4","created_at":"2026-03-01T00:00:00Z","closed_at":"2026-03-01T02:00:00Z","pull_request":{},"user":{"id":3,"type":"Bot"}},
 {"number":5,"html_url":"https://github.com/slavakurilyak/awesome-ai-agents/issues/5","created_at":"2026-03-02T00:00:00Z","user":{"id":2,"type":"User"}}
 ]]`
	var pages [][]ticket
	if err := json.Unmarshal([]byte(input), &pages); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	a, merges, err := analyze(pages, now)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	const credits = `{"projects":[{"project_id":"a","submitted_by":[{"status":"accepted_submission","evidence_url":"https://github.com/slavakurilyak/awesome-ai-agents/issues/1","acceptance_url":"https://github.com/slavakurilyak/awesome-ai-agents/pull/2"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, "contributions.json"), []byte(credits), 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.accept(dir, merges); err != nil {
		t.Fatal(err)
	}
	p := a.Recent
	p.finish()
	got := []int{p.Issues, p.Closed, p.PRs, p.Merged, p.Authors, p.First, p.Returning, p.Repeat, p.Accepted, p.FromIssues, p.Missing}
	want := []int{1, 1, 3, 2, 2, 1, 1, 1, 1, 1, 4}
	for i, n := range want {
		if got[i] != n {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	if *p.Median != 3 {
		t.Fatal("expected 3 hours")
	}
	if a.Months["2026-03"].Merged != 1 {
		t.Fatal("merge belongs to March")
	}
	pages[0] = append(pages[0], pages[0][4])
	if _, _, err := analyze(pages, now); err == nil {
		t.Fatal("duplicate page entry accepted")
	}
}

func TestDisclosureCounts(t *testing.T) {
	p := newPeriod()
	for _, body := range []string{"missing", "## AI disclosure\nAI was used", "## AI disclosure\nAI was not used",
		`## AI disclosure
AI was used
Harness: Claude Code CLI
Model: claude-opus-5-5
Harness: Claude Code
Model: Claude Opus 5.5
Harness: Cursor
Model: model not shown`,
		"## AI disclosure\nAI was used\nHarness: [link](https://example.com)\nModel: private-value"} {
		p.countDisclosure(assessSubmissionDisclosure(body))
	}
	got := [8]int{p.Incomplete, p.Missing, p.NoAI, p.AI, p.Pairs["Claude Code / Claude Opus 5.5"], p.Models["Not shown"], p.Families["Claude"], p.Harness["Claude Code"]}
	if got != [8]int{1, 1, 1, 2, 1, 1, 1, 1} {
		t.Fatalf("wrong counts: %v", got)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"example.com", "private-value"} {
		if strings.Contains(string(raw), value) {
			t.Fatal("raw submission content published")
		}
	}
}

func TestDisclosureCoverageKeepsUncertainAnswersOutOfRankings(t *testing.T) {
	p := newPeriod()
	for _, body := range []string{
		"No answer",
		"## AI disclosure\nAI was used\nHarness: Editor",
		"## AI disclosure\nAI was used\nAI was not used\nEditor | v2",
		"## AI disclosure\nAI was not used",
	} {
		p.countDisclosure(assessSubmissionDisclosure(body))
	}
	if p.Missing != 1 || p.Incomplete != 1 || p.NeedsReview != 1 || p.NoAI != 1 || p.AI != 0 ||
		len(p.Harness)+len(p.Models)+len(p.Families)+len(p.Pairs) != 0 {
		t.Fatalf("incorrect disclosure coverage: %+v", p)
	}
}
