package main

import (
	"path/filepath"
	"strings"
	"testing"

	"awesome-ai-agents/internal/contributions"
	"awesome-ai-agents/internal/projectdata"
)

func TestFormatSourcesDistinguishesSDKLinks(t *testing.T) {
	got := formatSources([]projectdata.Source{
		{Source: "github", Label: "GitHub (Python SDK)", SourceURL: "https://github.com/example/python"},
		{Source: "github", Label: "GitHub (JavaScript SDK)", SourceURL: "https://github.com/example/javascript"},
		{Source: "docs", SourceURL: "https://example.com/docs"},
	})
	for _, want := range []string{`href="https://github.com/example/python">GitHub (Python SDK)`, `href="https://github.com/example/javascript">GitHub (JavaScript SDK)`, `href="https://example.com/docs">docs`} {
		if !strings.Contains(got, want) {
			t.Errorf("source links missing %q: %s", want, got)
		}
	}
}

func TestRecordedBackfillSupportsRollingWindows(t *testing.T) {
	p := projectdata.Project{Sources: []projectdata.Source{{
		Source: "github", SourceURL: "https://github.com/example/agent",
	}}}
	october, monthly, weekly, december := 100, 150, 175, 200
	path := filepath.Join(t.TempDir(), "history.json")
	err := projectdata.WriteJSON(path, projectdata.History{Snapshots: []projectdata.HistoryRow{
		{Repository: "example/agent", Date: "2026-10-05", Stars: &october, Status: "active"},
		{Repository: "example/agent", Date: "2026-11-03", Stars: &monthly, SourceURL: "https://example.org/snapshots"},
		{Repository: "example/agent", Date: "2026-11-26", Stars: &weekly, SourceURL: "https://example.org/snapshots"},
		{Repository: "example/agent", Date: "2026-12-03", Stars: &december, Status: "active"},
		{Repository: "example/agent", Date: "2026-12-04", Stars: &december, SourceURL: "https://example.org/snapshots"},
	}}, true)
	if err != nil {
		t.Fatal(err)
	}
	var saved projectdata.History
	if err := projectdata.ReadJSON(path, &saved); err != nil {
		t.Fatal(err)
	}
	history := indexHistory(saved)
	for _, test := range []struct{ window, days, gain int }{
		{latestGrowthWindow, 59, 100}, {7, 7, 25}, {30, 30, 50},
	} {
		got := projectGrowth(p, history, test.window)
		if got == nil || got.Days != test.days || got.Delta != test.gain {
			t.Errorf("window %d: got %#v, want %d stars over %d days", test.window, got, test.gain, test.days)
		}
	}
}

func TestRankingCoverageCountsProjectsOnce(t *testing.T) {
	baseline, latest := 100, 110
	project := projectdata.Project{
		Project: "Agent",
		Sources: []projectdata.Source{{
			Source: "github", SourceURL: "https://github.com/example/agent", Stars: &latest,
		}},
	}
	history := map[string][]projectdata.HistoryRow{
		"example/agent": {
			{Date: "2026-11-26", Stars: &baseline},
			{Date: "2026-12-03", Stars: &latest},
		},
	}
	data := projectdata.Data{Agents: []projectdata.Project{project, project}}
	items, measured, eligible := risingProjects(data, nil, history, 7)
	if len(items) != 1 || measured != 1 || eligible != 1 {
		t.Fatalf("got %d ranked, %d measured, %d eligible, want one each", len(items), measured, eligible)
	}
}

func TestRenderProvenanceShowsRolesOwnerAndEscapedEvidence(t *testing.T) {
	project := projectdata.Project{
		ID: "example-agent-12345678",
		Sources: []projectdata.Source{{
			SourceURL:       "https://github.com/old-owner/example-agent",
			RepositoryOwner: "CurrentOrg", RepositoryOwnerURL: "https://github.com/CurrentOrg",
		}},
	}
	credit := contributions.Project{
		ProjectID: project.ID,
		SubmittedBy: []contributions.Credit{{
			Login: "founder", EvidenceURL: "https://github.com/slavakurilyak/awesome-ai-agents/issues/10?x=1&y=2",
			AcceptanceURL: "https://github.com/slavakurilyak/awesome-ai-agents/pull/11", FounderTeamClaim: true,
		}},
		MaintainedBy: []contributions.Credit{{
			Login: "maintainer", EvidenceURL: "https://github.com/example/example-agent/blob/main/MAINTAINERS.md", Status: "self_reported",
		}},
	}
	got := renderProvenance(project, credit)
	for _, want := range []string{"Submitted by:", "@founder", "self-reported founder/team", "Maintained by:", "@maintainer", "Repository owner:", "@CurrentOrg", "accepted PR", "&amp;y=2"} {
		if !strings.Contains(got, want) {
			t.Errorf("renderProvenance() missing %q in %s", want, got)
		}
	}
	if strings.Contains(got, "@old-owner") || strings.Contains(strings.ToLower(got), "catalogued by") {
		t.Fatalf("renderProvenance() used stale owner or added cataloguer credit: %s", got)
	}
}

func TestRenderProvenanceShowsOwnerWithoutInferringMaintainer(t *testing.T) {
	project := projectdata.Project{Sources: []projectdata.Source{{SourceURL: "https://github.com/Founder/project"}}}
	got := renderProvenance(project, contributions.Project{})
	for _, want := range []string{"Repository owner:", "Submitted by:", "Maintained by:", "not yet recovered from repository history", "not yet verified"} {
		if !strings.Contains(got, want) {
			t.Errorf("renderProvenance() missing explicit unknown state %q: %s", want, got)
		}
	}
	roles := strings.SplitN(got, "Repository owner:", 2)[0]
	if strings.Contains(roles, "@Founder") {
		t.Fatalf("renderProvenance() inferred a contributor role from repository ownership: %s", got)
	}
}

func TestRenderProvenanceLabelsIntegrationCommit(t *testing.T) {
	url := "https://github.com/slavakurilyak/awesome-ai-agents/commit/6e6cdee4cad165385cc8d7614fa3e825524f2146"
	credit := contributions.Project{SubmittedBy: []contributions.Credit{{Login: "founder", EvidenceURL: "https://github.com/slavakurilyak/awesome-ai-agents/pull/1091", AcceptanceURL: url}}}
	got := renderProvenance(projectdata.Project{}, credit)
	if !strings.Contains(got, `href="`+url+`">integration commit</a>`) || strings.Contains(got, "accepted PR") {
		t.Fatalf("incorrect acceptance label: %s", got)
	}
}

func TestHeadingSlugMatchesGitHubAnchors(t *testing.T) {
	for heading, want := range map[string]string{
		"Cal.ai":                   "calai",
		"GPT Researcher by Tavily": "gpt-researcher-by-tavily",
		"Agent-007":                "agent-007",
		"📈 Star Growth":            "-star-growth",
		"Upload-Post MCP":          "upload-post-mcp",
	} {
		if got := headingSlug(heading); got != want {
			t.Errorf("headingSlug(%q) = %q, want %q", heading, got, want)
		}
	}
}

func TestRenderCategoryLegendLinksProjectsUnderEachCategory(t *testing.T) {
	d := projectdata.Data{Agents: []projectdata.Project{
		{Project: "Today", Categories: []string{"AI Agents"}},
		{Project: "Today", Categories: []string{"AI Agents"}},
		{Project: "Zed <Agent>", Categories: []string{"AI Agents", "Terminal-Friendly"}},
		{Project: "Empty Category Owner", Categories: []string{"Unlisted"}},
	}}
	categories := []categoryInfo{{"AI Agents", "🤖"}, {"Terminal-Friendly", "💻"}, {"Unused", "❓"}}
	got := renderCategoryLegend(d, categories, []string{"Today"})
	for _, want := range []string{
		"[🤖 AI Agents](catalog/categories/ai-agents.md) (2)",
		"[💻 Terminal-Friendly](catalog/categories/terminal-friendly.md) (1)",
		"[ Unlisted](catalog/categories/unlisted.md) (1)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("legend missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Unused") {
		t.Errorf("legend listed an empty category:\n%s", got)
	}
	if strings.Index(got, "AI Agents") > strings.Index(got, "Terminal-Friendly") {
		t.Error("categories are not in yaml order")
	}
}

func TestCatalogFrameUsesSharedContentAndAdjustsContributionLink(t *testing.T) {
	template := "Shared header\n## 🧭 Browse by Category\nREADME body\n## 🙋‍♂️ Hire Me\n[contribution guide](CONTRIBUTING.md)\n## 🚀 Star History\n"
	header, footer, err := catalogFrame(template)
	if err != nil {
		t.Fatal(err)
	}
	if header != "Shared header\n" || !strings.Contains(footer, "## 🚀 Star History") {
		t.Fatalf("unexpected catalog frame %q / %q", header, footer)
	}
	for _, prefix := range []string{"../", "../../"} {
		if got := catalogFooter(footer, prefix); !strings.Contains(got, "("+prefix+"CONTRIBUTING.md)") {
			t.Errorf("footer link missing prefix %q: %s", prefix, got)
		}
	}
	if _, _, err := catalogFrame("missing markers"); err == nil {
		t.Fatal("expected an error when template markers are missing")
	}
}

func TestRecoveredActivityIsSeparateFromNetGrowth(t *testing.T) {
	before, after := 125, 130
	project := projectdata.Project{Project: "Agent", Sources: []projectdata.Source{{
		Source: "github", SourceURL: "https://github.com/Example/Agent", Stars: &after,
	}}}
	data := projectdata.Data{Agents: []projectdata.Project{project, project}}
	history := projectdata.History{Snapshots: []projectdata.HistoryRow{
		{Repository: "example/agent", Date: "2026-12-11", Status: "active", Stars: &before},
		{Repository: "example/agent", Date: "2026-12-13", Status: "active", Stars: &after},
	}}
	if got := renderActivity(data, history, nil); got != "" {
		t.Fatalf("unexpected activity for legacy snapshots: %s", got)
	}
	history.GitHubStarsCreated = map[string]map[string]int{
		"2026-12-12": {"example/agent": 15},
	}
	text := renderActivity(data, history, nil)
	for _, want := range []string{"2026-12-12", "1 of 1", "(15)", "UTC"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in %s", want, text)
		}
	}
	rows := indexHistory(history)
	if got := projectGrowth(project, rows, latestGrowthWindow); got == nil || got.Days != 2 || got.Delta != 5 {
		t.Fatalf("unexpected net growth: %+v", got)
	}
	if projectGrowth(project, rows, 1) != nil {
		t.Fatal("activity created a spurious one-day baseline")
	}
	if got := renderActivity(data, history, []item{{Project: project}}); got != "" {
		t.Fatalf("included a top repository: %s", got)
	}
}
