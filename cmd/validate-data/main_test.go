package main

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"awesome-ai-agents/internal/projectdata"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSubmissionRequiresStoredAndLivePublicRepository(t *testing.T) {
	description := "An agent with observable behavior."
	project := projectdata.Project{
		ID: "vetto-877ec6bb", Project: "Vetto", ProjectDescription: &description,
		HasPublicRepository: true, Categories: []string{"AI Agents"},
		Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/shleder/vetto", RepositoryCheckedAt: "2026-12-03T12:00:00Z", RepositoryStatus: "not_found"}},
	}
	status, calls := http.StatusOK, 0
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"private":false,"archived":false}`)), Header: make(http.Header)}, nil
	})}
	if err := validateProject(client, t.TempDir(), project); err == nil || calls != 0 {
		t.Fatalf("retained unavailable project passed strict check or reached GitHub: err=%v calls=%d", err, calls)
	}
	project.Sources[0].RepositoryStatus = "active"
	status = http.StatusNotFound
	if err := validateProject(client, t.TempDir(), project); err == nil || calls != 1 {
		t.Fatalf("stale active status passed live 404 check: err=%v calls=%d", err, calls)
	}
	status = http.StatusOK
	if err := validateProject(client, t.TempDir(), project); err != nil {
		t.Fatalf("public repository rejected: %v", err)
	}
}
