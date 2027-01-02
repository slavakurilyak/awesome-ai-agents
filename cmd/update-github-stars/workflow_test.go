package main

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"awesome-ai-agents/internal/projectdata"
	"gopkg.in/yaml.v3"
)

func TestNeuron404CompletesRefreshAndFlagsHealth(t *testing.T) {
	// The Go commands locate the catalog relative to their source files.
	// Run them in a disposable module so generation cannot touch the checkout.
	root := t.TempDir()
	run := func(dir, command string, args ...string) string {
		t.Helper()
		cmd := exec.Command(command, args...)
		cmd.Dir = dir
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", command, args, err, output)
		}
		return string(output)
	}
	run(projectdata.Root(), "cp", "-R", "go.mod", "go.sum", "cmd", "internal", "scripts",
		"README.template.md", "awesome-categories.yaml", root)
	run(root, "git", "init", "-q")
	run(root, "git", "-c", "user.name=Test", "-c", "user.email=test@example.org",
		"commit", "--allow-empty", "--no-gpg-sign", "-qm", "Fixture for health audit")
	write := func(name, contents string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("awesome-agents.json", `{"agents":[{
		"id":"neuron-9c6ed6ae", "project":"Neuron", "project_description":"Terminal coding agent",
		"categories":["AI Agents"], "has_public_repository":true,
		"sources":[{"source":"github", "source_url":"https://github.com/RAHUL-DevelopeRR/neuron-v2"}]
	}]}`, 0644)
	write("contributions.json", `{"projects":[]}`, 0644)
	write("github-star-activity.json", `{"repositories":{
		"rahul-developerr/neuron-v2":{"repository_id":1231755338,"start":"2026-05-07"}
	}}`, 0644)

	client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/repos/rahul-developerr/neuron-v2" {
			t.Fatalf("unexpected request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})}
	if err := refresh(root, false, true, client); err != nil {
		t.Fatal(err)
	}

	// Neuron originally failed after snapshot collection, during workflow validation.
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct{ Name, Run string }
		}
	}
	raw, err := os.ReadFile(filepath.Join(projectdata.Root(), ".github/workflows/github-stars.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(raw, &workflow); err != nil {
		t.Fatal(err)
	}
	stepScript := func(job, name string) string {
		t.Helper()
		for _, step := range workflow.Jobs[job].Steps {
			if step.Name == name {
				return step.Run
			}
		}
		t.Fatalf("missing workflow step %q in %s", name, job)
		return ""
	}
	t.Setenv("GITHUB_STEP_SUMMARY", filepath.Join(root, "summary"))
	validation := run(root, "bash", "-eo", "pipefail", "-c", stepScript("refresh", "Regenerate and validate catalog"))
	if !strings.Contains(validation, "completed: 1; missing: 0") ||
		!strings.Contains(validation, "REVIEW rahul-developerr/neuron-v2: not_found") {
		t.Fatalf("expected a complete snapshot with a review notice, got %q", validation)
	}

	// gh returns partial GraphQL data and exits nonzero for an unavailable repository.
	write("gh", `#!/bin/sh
echo '{"data":{"r0":null},"errors":[{"type":"NOT_FOUND"}]}'
exit 1
`, 0755)
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	audit := exec.Command("bash", "-eo", "pipefail", "-c", stepScript("health", "Check repositories and linked paths"))
	audit.Dir = root
	output, err := audit.CombinedOutput()
	if audit.ProcessState == nil || audit.ProcessState.ExitCode() != 1 {
		t.Fatalf("expected health job to fail for Neuron: %v\n%s", err, output)
	}
	var flag struct {
		Reason     string
		Sources    [][2]string
		ExpectedID int64 `json:"expected_id"`
	}
	_, record, found := strings.Cut(string(output), "HEALTH_FLAG ")
	line, _, _ := strings.Cut(record, "\n")
	if !found || json.Unmarshal([]byte(line), &flag) != nil ||
		flag.Reason != "repository unavailable" || flag.ExpectedID != 1231755338 ||
		len(flag.Sources) != 1 || flag.Sources[0] != [2]string{"neuron-9c6ed6ae", "https://github.com/RAHUL-DevelopeRR/neuron-v2"} {
		t.Fatalf("missing or incorrect Neuron health flag:\n%s", output)
	}
}

func TestDailyRefreshDispatch(t *testing.T) {
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct{ Run string }
		}
	}
	raw, err := os.ReadFile(filepath.Join(projectdata.Root(), ".github/workflows/schedule-github-stars.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(raw, &workflow); err != nil {
		t.Fatal(err)
	}
	script := workflow.Jobs["dispatch"].Steps[0].Run
	dir := t.TempDir()
	// Pin the actual UTC date even when the cron event was due yesterday.
	for name, body := range map[string]string{
		"date": `test "$*" = "-u +%FT00:00:00Z"
echo 2027-01-01T00:00:00Z`,
		"gh": `workflow=repos/owner/repo/actions/workflows/github-stars.yml
case "$*" in
  "api --paginate $workflow/runs?branch=main&per_page=100")
    printf '%s' "$PAGES"
    exit "$API_STATUS" ;;
  "api --method POST $workflow/dispatches -f ref=main")
    echo dispatched ;;
  *) exit 2 ;;
esac`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh -e\n"+body+"\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GITHUB_REPOSITORY", "owner/repo")
	const yesterday = `{"workflow_runs":[{"status":"completed","created_at":"2026-12-31T02:00:00Z","run_started_at":"2026-12-31T02:00:01Z"}]}`
	for _, tc := range []struct {
		name, pages, status string
		wantDispatches      int
		wantError           bool
	}{
		{"new day", yesterday, "0", 1, false},
		{"first run", `{"workflow_runs":[]}`, "0", 1, false},
		{"in flight", `{"workflow_runs":[{"status":"in_progress","created_at":"2026-12-31T23:59:00Z"}]}`, "0", 0, false},
		{"queued", `{"workflow_runs":[{"status":"queued","run_started_at":null}]}`, "0", 0, false},
		{"published", `{"workflow_runs":[{"status":"completed","conclusion":"success","created_at":"2027-01-01T01:00:00Z"}]}`, "0", 0, false},
		{"failed today", `{"workflow_runs":[{"status":"completed","conclusion":"failure","created_at":"2027-01-01T00:00:00Z"}]}`, "0", 0, false},
		{"older rerun", yesterday + "\n" + `{"workflow_runs":[{"status":"completed","created_at":"2026-12-01T02:00:00Z","run_started_at":"2027-01-01T01:00:00Z"}]}`, "0", 0, false},
		{"pagination failed", yesterday, "1", 0, true},
		{"empty response", "", "0", 0, true},
		{"invalid response", `{"message":"Forbidden"}`, "0", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PAGES", tc.pages)
			t.Setenv("API_STATUS", tc.status)
			output, err := exec.Command("bash", "-eo", "pipefail", "-c", script).CombinedOutput()
			if (err != nil) != tc.wantError || strings.Count(string(output), "dispatched\n") != tc.wantDispatches {
				t.Fatalf("unexpected scheduler result: %v\n%s", err, output)
			}
		})
	}
}
