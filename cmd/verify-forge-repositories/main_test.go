package main

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"awesome-ai-agents/internal/projectdata"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestVerifierAssignsIDAndChecksOnlyNewSubmission(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
	}{
		{"public", http.StatusOK},
		{"unavailable", http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			description := "An agent with observable behavior."
			retained := projectdata.Project{ID: "vetto-877ec6bb", Project: "Vetto", ProjectDescription: &description, HasPublicRepository: true, Categories: []string{"AI Agents"}, Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/shleder/vetto", RepositoryCheckedAt: "2026-12-03T12:00:00Z", RepositoryStatus: "not_found"}}}
			submission := projectdata.Project{Project: "New Agent", ProjectDescription: &description, HasPublicRepository: true, Categories: []string{"AI Agents"}, Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/example/new-agent", RepositoryCheckedAt: "<set by forge verifier>", RepositoryStatus: "active"}}}
			examples := projectdata.Source{Source: "github examples", SourceURL: "https://github.com/Example/new-agent/tree/main/examples"}
			submission.Sources = append([]projectdata.Source{examples}, submission.Sources...)
			root := t.TempDir()
			path := filepath.Join(root, "awesome-agents.json")
			if err := projectdata.WriteJSON(path, projectdata.Data{Agents: []projectdata.Project{retained, submission}}, true); err != nil {
				t.Fatal(err)
			}
			calls := 0
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.String() != "https://api.github.com/repos/example/new-agent" {
					t.Fatalf("unexpected forge request: %s", r.URL)
				}
				return &http.Response{StatusCode: test.status, Body: io.NopCloser(strings.NewReader(`{"private":false,"archived":false}`)), Header: make(http.Header)}, nil
			})}
			err := runWithClient(root, "New Agent", false, client)
			if (err == nil) != (test.status == http.StatusOK) || calls != 1 {
				t.Fatalf("verify: err=%v, requests=%d", err, calls)
			}
			var got projectdata.Data
			if err := projectdata.ReadJSON(path, &got); err != nil {
				t.Fatal(err)
			}
			if got.Agents[1].Sources[0] != examples {
				t.Fatalf("supplementary link changed: %+v", got.Agents[1].Sources[0])
			}
			if got.Agents[0].Sources[0].RepositoryStatus != "not_found" || got.Agents[1].ID == "" {
				t.Fatalf("unexpected retained or new project: %+v", got.Agents)
			}
			err = projectdata.Validate(projectdata.Data{Agents: []projectdata.Project{got.Agents[1]}})
			if (err == nil) != (test.status == http.StatusOK) {
				t.Fatalf("submission eligibility: %v", err)
			}
			if test.status == http.StatusOK {
				if err := projectdata.ValidateCatalog(got); err != nil {
					t.Fatalf("catalog validation: %v", err)
				}
			}
		})
	}
}
