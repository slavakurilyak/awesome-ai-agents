package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type issuePageTransport func(*http.Request) (*http.Response, error)

func (f issuePageTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchCapturesIssueAndPRDeclarationsAcrossPolls(t *testing.T) {
	root := t.TempDir()
	const repository = "example/catalog"
	issue := map[string]any{
		"number": 1, "state": "open", "updated_at": "2026-12-01T10:00:00Z",
		"created_at": "2026-11-29T10:00:00Z",
		"html_url":   "https://github.com/example/catalog/issues/1",
		"user":       map[string]any{"login": "submitter", "id": 11},
		"body":       "### AI disclosure\nAI was used\n### AI disclosure details\nOpenCode | meta/muse-ember-1.1:free",
	}
	pr := map[string]any{
		"number": 2, "state": "open", "updated_at": "2026-12-01T10:01:00Z",
		"html_url": "https://github.com/example/catalog/pull/2", "pull_request": map[string]any{},
		"user": map[string]any{"login": "submitter", "id": 11},
		"body": "## AI disclosure (required)\n- [x] AI was used\n- [ ] AI was not used",
	}
	page := []map[string]any{issue, pr}
	wantState := "open"
	client := &http.Client{Transport: issuePageTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != "GET" || req.URL.Query().Get("state") != wantState {
			t.Fatalf("unexpected request %s %s", req.Method, req.URL)
		}
		raw, err := json.Marshal(page)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(raw))}, nil
	})}
	poll := func() ([]candidate, string) {
		t.Helper()
		var output bytes.Buffer
		if err := fetchRepository(root, repository, client, &output); err != nil {
			t.Fatal(err)
		}
		var report struct {
			Items  []candidate `json:"open_items"`
			Cursor string      `json:"next_cursor"`
		}
		if err := json.Unmarshal(output.Bytes(), &report); err != nil {
			t.Fatal(err)
		}
		return report.Items, report.Cursor
	}
	readLedger := func() string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, disclosureLedgerFile))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	items, cursor := poll()
	if len(items) != 2 || items[0].Disclosure == nil || items[1].Disclosure == nil {
		t.Fatalf("expected two assessed submissions, got %+v", items)
	}
	if items[0].CreatedAt != issue["created_at"] || items[0].UpdatedAt != issue["updated_at"] {
		t.Fatal("review must distinguish original submission date from later edits")
	}
	if items[0].Disclosure.Status != disclosureComplete || len(items[0].Disclosure.Tools) != 1 ||
		items[0].Disclosure.Tools[0].Model != "meta/muse-ember-1.1:free" {
		t.Fatalf("issue model was lost: %+v", items[0].Disclosure)
	}
	if items[1].Kind != "pull_request" || items[1].Disclosure.Status != disclosureIncomplete || items[1].Disclosure.Reason == "" {
		t.Fatalf("missing PR assessment: %+v", items[1])
	}
	first := readLedger()
	poll()
	if first != readLedger() {
		t.Fatal("polling the same submissions twice changed the ledger")
	}
	if err := acknowledge(root, cursor); err != nil {
		t.Fatal(err)
	}

	issue["body"] = "### AI disclosure\nAI was used"
	issue["state"] = "closed"
	issue["updated_at"] = "2026-12-01T11:00:00Z"
	page = []map[string]any{issue}
	wantState = "all"
	items, _ = poll()
	if len(items) != 0 || strings.Contains(readLedger(), "meta/muse-ember-1.1:free") {
		t.Fatal("a closed submission must update the graph without returning to the open review queue")
	}
}
