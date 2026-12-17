package main

import (
	"errors"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"awesome-ai-agents/internal/projectdata"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRetryCompletesOnlyFailedRepositories(t *testing.T) {
	root := t.TempDir()
	if output, err := exec.Command("git", "init", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	dataPath := filepath.Join(root, "awesome-agents.json")
	historyPath := filepath.Join(root, "github-stars-history.json")
	data := projectdata.Data{Agents: []projectdata.Project{
		{Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/example/one"}}},
		{Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/example/two"}}},
	}}
	if err := projectdata.WriteJSON(dataPath, data, true); err != nil {
		t.Fatal(err)
	}
	requests := map[string]int{}
	client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		requests[req.URL.Path]++
		if strings.HasSuffix(req.URL.Path, "/two") && requests[req.URL.Path] == 1 {
			return nil, errors.New("temporary failure")
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader(`{"stargazers_count":12,"archived":false}`))}, nil
	})}
	if err := refresh(root, false, false, client); err == nil {
		t.Fatal("partial refresh must report the failure")
	}
	if err := refresh(root, true, false, client); err == nil {
		t.Fatal("independent check must detect the missing repository")
	}
	if err := refresh(root, false, true, client); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err := refresh(root, true, false, client); err != nil {
		t.Fatalf("check after retry: %v", err)
	}
	if err := refresh(root, false, true, client); err != nil {
		t.Fatalf("retry on a complete day: %v", err)
	}
	if requests["/repos/example/one"] != 1 || requests["/repos/example/two"] != 2 {
		t.Fatalf("unexpected request counts: %v", requests)
	}
	var history projectdata.History
	if err := projectdata.ReadJSON(historyPath, &history); err != nil {
		t.Fatal(err)
	}
	if len(history.Snapshots) != 2 || history.Snapshots[0].Date != time.Now().UTC().Format("2006-01-02") {
		t.Fatalf("unexpected saved history: %+v", history.Snapshots)
	}
}

func TestCompletedTodayRequiresMatchingPersistedMetadata(t *testing.T) {
	stars := 42
	checked := "2026-12-03T08:00:00Z"
	source := &projectdata.Source{Stars: &stars, StarsLastUpdated: &checked, RepositoryStatus: "active", RepositoryCheckedAt: checked}
	repos := map[string][]*projectdata.Source{"example/agent": {source}}
	history := projectdata.History{Snapshots: []projectdata.HistoryRow{{
		Repository: "Example/Agent", Date: "2026-12-03", Stars: &stars, Status: "active",
	}}}
	if !completedToday(repos, history, "2026-12-03")["example/agent"] {
		t.Fatal("matching legacy snapshot should be complete")
	}
	source.RepositoryStatus = "check_failed"
	if completedToday(repos, history, "2026-12-03")["example/agent"] {
		t.Fatal("failed refresh must be retried")
	}
	source.RepositoryStatus = "active"
	history.Snapshots[0].ObservedAt = "2026-12-03T07:00:00Z"
	if completedToday(repos, history, "2026-12-03")["example/agent"] {
		t.Fatal("a partially saved refresh must be retried even when stars match")
	}
	history.Snapshots[0].ObservedAt = ""
	history.Snapshots[0].SourceURL = "https://example.com/backfill"
	if completedToday(repos, history, "2026-12-03")["example/agent"] {
		t.Fatal("third-party history does not prove the daily refresh ran")
	}
}

func TestCompletedTodayAcceptsNotFoundAndRejectsIncompleteWrites(t *testing.T) {
	source := &projectdata.Source{RepositoryStatus: "not_found", RepositoryCheckedAt: "2026-12-03T08:00:00Z"}
	repos := map[string][]*projectdata.Source{"example/agent": {source}}
	history := projectdata.History{Snapshots: []projectdata.HistoryRow{{
		Repository: "example/agent", Date: "2026-12-03", Status: "not_found",
	}}}
	if !completedToday(repos, history, "2026-12-03")["example/agent"] {
		t.Fatal("recorded 404 should be complete and reported for review")
	}
	history.Snapshots = nil
	if completedToday(repos, history, "2026-12-03")["example/agent"] {
		t.Fatal("metadata without a saved history row must be retried")
	}
}
