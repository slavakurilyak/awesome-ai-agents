package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTraffic(t *testing.T) {
	for _, tc := range []struct {
		key, body string
		valid     bool
	}{
		{"views", `{"count":3,"uniques":2,"views":[{"timestamp":"2026-12-01T00:00:00Z","count":3,"uniques":2}]}`, true},
		{"clones", `{"count":0,"uniques":0,"clones":[]}`, true},
		{"popular/paths", `[{"path":"/a","count":5,"uniques":4}]`, true},
		{"popular/referrers", `[{"referrer":"Google","count":4,"uniques":3}]`, true},
		{"popular/referrers", `[]`, true},
		{"popular/paths", `null`, false},
		{"popular/referrers", `[{"count":1,"uniques":1}]`, false},
		{"clones", `{"message":"Forbidden"}`, false},
		{"views", `{"count":1,"uniques":2,"views":[]}`, false},
		{"views", `{"count":2,"uniques":1,"views":[{"timestamp":"2026-12-01T00:00:00Z","count":1,"uniques":1},{"timestamp":"2026-12-01T00:00:00Z","count":1,"uniques":1}]}`, false},
	} {
		if got := validate(tc.key, []byte(tc.body)) == nil; got != tc.valid {
			t.Errorf("%s: expected valid=%v for %s", tc.key, tc.valid, tc.body)
		}
	}
}

func TestRollingWindows(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "report.md")
	raw := `{"repository":"slavakurilyak/awesome-ai-agents","captured_at":"2026-12-27T06:37:00Z","traffic":{"views":{"count":3,"uniques":2,"views":[{"timestamp":"2026-12-26T00:00:00Z","count":3,"uniques":2}]},"clones":{"count":4,"uniques":3,"clones":[{"timestamp":"2026-12-26T00:00:00Z","count":4,"uniques":3}]},"popular/paths":[],"popular/referrers":[]}}`
	next := strings.ReplaceAll(strings.ReplaceAll(raw, "12-27", "12-28"), "count\":3", "count\":5")
	for day, data := range map[string]string{"2026-12-27": raw, "2026-12-28": next} {
		if err := os.WriteFile(filepath.Join(dir, day+".json"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := report(dir, out); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "| 2026-12 | 1 | 5 | 4 |") {
		t.Fatal(string(body))
	}
}

func TestSponsorCoverage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "activity.json")
	raw := `{"as_of_utc":"2026-03-01","last_30_days":{"issues_opened":8,"prs_opened":2,"ai_used":3,"no_ai":1,"harnesses":{"Cursor":2,"Codex":2},"models":{"Other":1,"Not shown":2,"Claude Opus 5":1}}}`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := activitySummary(&b, path); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"4 of 10", "40.0%", "Codex (2), Cursor (2)", "Claude Opus 5 (1)"} {
		if !strings.Contains(b.String(), expected) {
			t.Fatal(b.String())
		}
	}
	if strings.Contains(b.String(), "Not shown") {
		t.Fatal("hidden model counted as a named model")
	}
}
