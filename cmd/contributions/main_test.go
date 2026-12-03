package main

import (
	"path/filepath"
	"testing"

	"awesome-ai-agents/internal/projectdata"
)

func TestAssignIDsWithRetainedUnavailableProject(t *testing.T) {
	description := "An agent with observable behavior."
	data := projectdata.Data{Agents: []projectdata.Project{
		{ID: "vetto-877ec6bb", Project: "Vetto", ProjectDescription: &description, HasPublicRepository: true, Categories: []string{"AI Agents"}, Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/shleder/vetto", RepositoryStatus: "not_found", RepositoryCheckedAt: "2026-12-03T12:00:00Z"}}},
		{Project: "New Agent", ProjectDescription: &description, HasPublicRepository: true, Categories: []string{"AI Agents"}, Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/example/new-agent", RepositoryStatus: "active", RepositoryCheckedAt: "2026-12-03T12:00:00Z"}}},
	}}
	root := t.TempDir()
	path := filepath.Join(root, "awesome-agents.json")
	if err := projectdata.WriteJSON(path, data, true); err != nil {
		t.Fatal(err)
	}
	if err := assignIDs(root); err != nil {
		t.Fatalf("assignIDs failed with retained unavailable project: %v", err)
	}
	var got projectdata.Data
	if err := projectdata.ReadJSON(path, &got); err != nil {
		t.Fatal(err)
	}
	if got.Agents[0].ID != "vetto-877ec6bb" || got.Agents[1].ID == "" {
		t.Fatalf("unexpected project IDs: %q, %q", got.Agents[0].ID, got.Agents[1].ID)
	}
}
