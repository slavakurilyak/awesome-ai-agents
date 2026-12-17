package main

import (
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"awesome-ai-agents/internal/projectdata"
)

func TestRecoverActivityResumesWithoutChangingTotals(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "github-stars-history.json")
	keys := []string{"example/one", "example/two"}
	const today = "2026-12-13"
	var history projectdata.History
	stars := 100
	for _, key := range keys {
		for _, day := range []string{"2026-12-10", today} {
			history.Snapshots = append(history.Snapshots, projectdata.HistoryRow{
				Repository: key, Date: day, Stars: &stars, Status: "active",
			})
		}
	}
	requests := 0
	client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.Method != "GET" || req.URL.Host != "api.github.com" || req.URL.Query().Get("per_page") != "6" ||
			!strings.HasSuffix(req.URL.Path, "/stargazers/history") || req.Header.Get("X-GitHub-Api-Version") != "2022-11-28" {
			t.Fatalf("unexpected request %s %s", req.Method, req.URL)
		}
		if requests == 2 {
			return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
		}
		// Week of December 6. Friday was zero and Saturday had 15 new stars.
		body := `[{"week":1796515200,"total":16,"days":[1,0,0,0,0,0,15]}]`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	if err := recoverActivity(client, root, path, history, today, keys); err == nil {
		t.Fatal("expected a partial recovery error")
	}
	var saved projectdata.History
	if err := projectdata.ReadJSON(path, &saved); err != nil {
		t.Fatal(err)
	}
	if err := recoverActivity(client, root, path, saved, today, keys); err != nil {
		t.Fatal(err)
	}
	if err := projectdata.ReadJSON(path, &saved); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]int{
		"2026-12-11": {"example/one": 0, "example/two": 0},
		"2026-12-12": {"example/one": 15, "example/two": 15},
	}
	if !reflect.DeepEqual(saved.GitHubStarsCreated, want) || !reflect.DeepEqual(history.Snapshots, saved.Snapshots) {
		t.Fatalf("unexpected history: %+v", saved)
	}
	if err := recoverActivity(client, root, path, saved, today, keys); err != nil || requests != 3 {
		t.Fatalf("retry should request only missing activity: %v, %d requests", err, requests)
	}
}

func TestActivityGapsStayWithinObservationWindow(t *testing.T) {
	n := 42
	history := projectdata.History{Snapshots: []projectdata.HistoryRow{
		{Repository: "example/agent", Date: "2026-09-01", Status: "active", Stars: &n},
		{Repository: "example/agent", Date: "2026-12-13", Status: "active", Stars: &n},
		{Repository: "example/new", Date: "2026-12-13", Status: "active", Stars: &n},
	}}
	gaps := activityGaps(history, "2026-12-13", []string{"example/agent", "example/new"})
	if len(gaps) != 1 || len(gaps["example/agent"]) != 30 || gaps["example/agent"][29] != "2026-11-13" {
		t.Fatalf("unexpected gaps: %v", gaps)
	}
}

func TestInvalidActivityIsNeverRecordedAsZero(t *testing.T) {
	for _, body := range []string{
		`[{"week":1796515200,"total":0,"days":[0]}]`,
		`[{"week":1796515200,"total":0,"days":[null,0,0,0,0,0,0]}]`,
		`[{"week":1796515200,"total":7,"days":[0,0,0,0,0,0,0]}]`,
		`[{"week":1796515200,"total":0,"days":[-1,1,0,0,0,0,0]}]`,
	} {
		client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		if _, err := fetchActivity(client, t.TempDir(), "example/agent"); err == nil {
			t.Errorf("accepted invalid week %s", body)
		}
	}
}
