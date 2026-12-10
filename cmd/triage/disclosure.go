package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Use the Go pseudo-version for CHAOSS commit 7968e9e3c9c5dea291ed66810373d40d272f789e.
const disclosureModule = "github.com/chaoss/disclosure@v1.0.1-0.20261111125907-7968e9e3c9c5"

func disclosure(root string, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: go run ./cmd/triage disclosure {text [login...]|issue-body [login...]|pr-body [login...]|scan BASE..HEAD repo-path [login...]}")
	}

	var scannerArgs []string
	logins := args[1:]
	var disputes []string
	switch args[0] {
	case "text", "issue-body", "pr-body":
		scannerArgs = []string{"text", "--format=json", "--custom-tools=" + filepath.Join(root, "disclosure-tools.json")}
		if args[0] == "pr-body" {
			scannerArgs = append(scannerArgs, "--enable-checkbox-detection", "--cb-disclosed-ai=AI was used", "--cb-disclosed-noai=AI was not used")
		}
	case "scan":
		if len(args) < 3 {
			return errors.New("disclosure scan requires a commit range and a local repository path")
		}
		scannerArgs = []string{"scan", "--format=json", "--range=" + args[1], "--", args[2]}
		logins = args[3:]
	default:
		return fmt.Errorf("unknown disclosure mode %q; expected text, issue-body, pr-body, or scan", args[0])
	}

	// Maintainers provide contrary statements after reviewing the author's discussion.
	filteredLogins := make([]string, 0, len(logins))
	for _, value := range logins {
		if login, ok := strings.CutPrefix(value, "--dot-author-disputes="); ok {
			if login == "" {
				return errors.New("--dot-author-disputes requires a login")
			}
			disputes = append(disputes, strings.ToLower(login))
			continue
		}
		filteredLogins = append(filteredLogins, value)
	}
	logins = filteredLogins
	for _, login := range disputes {
		if !strings.HasSuffix(login, "-dot") || !slices.ContainsFunc(logins, func(value string) bool {
			return strings.EqualFold(value, login)
		}) {
			return fmt.Errorf("--dot-author-disputes must name a supplied -dot login: %s", login)
		}
	}

	installDir, err := os.MkdirTemp("", "triage-disclosure-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(installDir)

	install := exec.Command("go", "install", disclosureModule)
	install.Dir = installDir
	install.Env = append(install.Environ(), "GOBIN="+installDir)
	install.Stderr = os.Stderr
	if err := install.Run(); err != nil {
		return fmt.Errorf("install pinned CHAOSS Disclosure: %w", err)
	}

	scanner := exec.Command(filepath.Join(installDir, "disclosure"), scannerArgs...)
	scanner.Stdin = os.Stdin
	var submissionBody []byte
	if args[0] == "issue-body" || args[0] == "pr-body" {
		submissionBody, err = io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read submission body: %w", err)
		}
		scanner.Stdin = bytes.NewReader(submissionBody)
	}
	scanner.Stderr = os.Stderr
	output, err := scanner.Output()
	var exitError *exec.ExitError
	if err != nil && (!errors.As(err, &exitError) || exitError.ExitCode() != 1) {
		return fmt.Errorf("run CHAOSS Disclosure: %w", err)
	}
	if !json.Valid(output) {
		return errors.New("CHAOSS Disclosure returned invalid JSON")
	}

	findings := map[string][]agentDisclosure{
		openAIDot:   {},
		museCode:    {},
		hermesAgent: {},
	}
	var declared *submissionDisclosure
	switch args[0] {
	case "issue-body", "pr-body":
		assessment := assessSubmissionDisclosure(string(submissionBody))
		declared = &assessment
		if args[0] == "pr-body" {
			collectPRDisclosures(string(submissionBody), findings)
		}
	case "scan":
		if err := collectCommitDisclosures(args[2], output, findings); err != nil {
			return err
		}
	}

	return json.NewEncoder(os.Stdout).Encode(struct {
		SubmissionDisclosure *submissionDisclosure `json:"ai_disclosure,omitempty"`
		CHAOSS               json.RawMessage       `json:"chaoss"`
		OpenAIDotFindings    []agentDisclosure     `json:"openai_dot_findings"`
		MuseCodeFindings     []agentDisclosure     `json:"muse_code_findings"`
		HermesAgentFindings  []agentDisclosure     `json:"hermes_agent_findings"`
		MatchedLogins        []string              `json:"matched_logins"`
		DotLoginAssumptions  []dotLoginAssumption  `json:"dot_login_assumptions"`
	}{
		SubmissionDisclosure: declared,
		CHAOSS:               output,
		OpenAIDotFindings:    findings[openAIDot],
		MuseCodeFindings:     findings[museCode],
		HermesAgentFindings:  findings[hermesAgent],
		MatchedLogins:        matchedDisclosureLogins(logins),
		DotLoginAssumptions:  dotLoginAssumptions(logins, disputes),
	})
}

func matchedDisclosureLogins(logins []string) []string {
	matches := make([]string, 0)
	for _, login := range logins {
		normalized := strings.ToLower(login)
		if strings.HasSuffix(normalized, "-dot") || normalized == "cursoragent" || normalized == "cursoragent[bot]" {
			matches = append(matches, login)
		}
	}
	return matches
}

type dotLoginAssumption struct {
	Login  string `json:"login"`
	Status string `json:"status"`
}

func dotLoginAssumptions(logins, disputes []string) []dotLoginAssumption {
	assumptions := make([]dotLoginAssumption, 0)
	for _, login := range logins {
		normalized := strings.ToLower(login)
		if !strings.HasSuffix(normalized, "-dot") {
			continue
		}
		status := "assumed_openai_dot"
		if slices.Contains(disputes, normalized) {
			status = "author_disputes"
		}
		assumptions = append(assumptions, dotLoginAssumption{Login: login, Status: status})
	}
	return assumptions
}
