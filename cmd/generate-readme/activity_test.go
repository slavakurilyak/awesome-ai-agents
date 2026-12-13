package main

import (
	"strings"
	"testing"
	"time"

	"awesome-ai-agents/internal/projectdata"
)

func TestActivityRankingRequiresCompleteWindowAndDeduplicates(t *testing.T) {
	stars := 150
	first := projectdata.Project{Project: "Alpha", Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/example/alpha", Stars: &stars}}}
	second := projectdata.Project{Project: "Beta", Sources: []projectdata.Source{{Source: "github", SourceURL: "https://github.com/example/beta", Stars: &stars}}}
	data := projectdata.Data{Agents: []projectdata.Project{first, first, second}}
	archive := activityArchive{Repositories: map[string]repositoryActivity{
		"example/alpha": {Start: "2026-12-10", Days: []int{1, 0, 7}},
		"example/beta":  {Start: "2026-12-11", Days: []int{4, 9}},
	}}
	activity, err := indexActivity(archive, projectdata.History{})
	if err != nil {
		t.Fatal(err)
	}
	end, _ := time.Parse(time.DateOnly, "2026-12-12")
	if total, ok := activityTotal(activity, "example/alpha", end, 3); !ok || total != 8 {
		t.Fatalf("got %d %v", total, ok)
	}
	if _, ok := activityTotal(activity, "example/beta", end, 3); ok {
		t.Fatal("partial window counted")
	}
	rendered := renderActivityRanking(data, activity, nil, end, 3)
	if !strings.Contains(rendered, "1 of 2") || !strings.Contains(rendered, "8 stars created") || strings.Contains(rendered, "Beta") {
		t.Fatal(rendered)
	}
	history := projectdata.History{GitHubStarsCreated: map[string]map[string]int{"2026-12-12": {"example/alpha": 2}}}
	activity, err = indexActivity(archive, history)
	if err != nil {
		t.Fatal(err)
	}
	if total, _ := activityTotal(activity, "example/alpha", end, 3); total != 3 {
		t.Fatalf("latest activity not used: %d", total)
	}
}

func TestSparklineRequiresCompleteHistory(t *testing.T) {
	end, _ := time.Parse(time.DateOnly, "2026-12-12")
	activity := activityIndex{"example/agent": {}}
	for i := 0; i < 360; i++ {
		activity["example/agent"][end.AddDate(0, 0, -i).Format(time.DateOnly)] = i / 30
	}
	if got, _ := sparkline(activity, "example/agent", end); len([]rune(got)) != 12 {
		t.Fatalf("unexpected chart %q", got)
	}
	delete(activity["example/agent"], end.Format(time.DateOnly))
	if got, _ := sparkline(activity, "example/agent", end); got != "" {
		t.Fatalf("partial history charted: %q", got)
	}
}
