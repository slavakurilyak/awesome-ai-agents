package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAssessSubmissionDisclosure(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		choice    string
		tools     []declaredToolUse
		needsHelp bool
	}{
		{
			name: "issue dropdown and model for each tool",
			body: "### AI disclosure\n\nAI was used\n\n### AI disclosure details\n\n" +
				"OpenCode | meta/muse-ember-1.1:free\nCursor | Model not shown\n\n### Suggested category\n\nAI Agents",
			choice: "used",
			tools: []declaredToolUse{
				{Tool: "OpenCode", Model: "meta/muse-ember-1.1:free"},
				{Tool: "Cursor", Model: "model not shown"},
			},
		},
		{
			name: "PR checkbox with optional description and new model",
			body: "## AI disclosure (required)\n\n- [x] AI was used\n- [ ] AI was not used\n" +
				"- Prepared with Claude Code | Claude Sonnet 4.5 | Drafted the description\n- Claude Code | Claude Opus 4.5",
			choice: "used",
			tools: []declaredToolUse{
				{Tool: "Claude Code", Model: "Claude Sonnet 4.5", Use: "Drafted the description"},
				{Tool: "Claude Code", Model: "Claude Opus 4.5"},
			},
		},
		{
			name:   "issue no AI and optional field omitted",
			body:   "### AI disclosure\n\nAI was not used\n\n### AI disclosure details\n\n_No response_",
			choice: "not used",
		},
		{
			name: "PR with previous template and no AI",
			body: "## AI disclosure (required)\n" +
				"We ask for AI disclosure so the community can understand how submissions were prepared. Projects are evaluated by the same criteria regardless of whether AI helped prepare the submission.\n" +
				"Select exactly one option. If you used AI to prepare this pull request, list the tools and explain how you used them.\n" +
				"- [ ] AI was used\n- [x] AI was not used",
			choice: "not used",
		},
		{
			name:   "freeform explicit no AI",
			body:   "**AI disclosure:** AI was not used",
			choice: "not used",
		},
		{
			name:      "legacy AI statement without model",
			body:      "**AI disclosure:** Drafted with Claude Code",
			needsHelp: true,
		},
		{
			name:      "both boxes checked",
			body:      "## AI disclosure (required)\n- [x] AI was used\n- [x] AI was not used\nCursor | model not shown",
			needsHelp: true,
		},
		{
			name:      "one tool lacks a model",
			body:      "### AI disclosure\nAI was used\n### AI disclosure details\nOpenCode | meta/muse-ember-1.1:free\nCursor",
			choice:    "used",
			needsHelp: true,
		},
		{
			name:      "placeholder model",
			body:      "## AI disclosure (required)\n- [x] AI was used\nCursor | <model>",
			choice:    "used",
			needsHelp: true,
		},
		{
			name:      "no AI declaration contradicts detail",
			body:      "## AI disclosure (required)\n- [x] AI was not used\nCursor | model not shown",
			choice:    "not used",
			needsHelp: true,
		},
		{
			name: "quotes and hidden text cannot supply declaration",
			body: "<!--\n## AI disclosure\nAI was not used\n-->\n" +
				"~~~md\n## AI disclosure\nAI was not used\n~~~\n> ## AI disclosure\n> AI was not used",
			needsHelp: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(test.body)
			wantStatus := disclosureComplete
			if test.needsHelp {
				wantStatus = disclosurePending
			}
			if got.Status != wantStatus || (len(got.FollowUp) > 0) != test.needsHelp || !reflect.DeepEqual(got.Tools, test.tools) {
				t.Fatalf("unexpected assessment: %+v", got)
			}
			switch test.choice {
			case "used", "not used":
				if got.AIUsed == nil || *got.AIUsed != (test.choice == "used") {
					t.Fatalf("unexpected choice: %v", got.AIUsed)
				}
			default:
				if got.AIUsed != nil {
					t.Fatalf("unexpected choice: %t", *got.AIUsed)
				}
			}
		})
	}
}

func TestAssessmentRejectsPlaceholderPairs(t *testing.T) {
	for _, row := range []string{"Tool | Model", "AI was used | declined", "declined | declined"} {
		result := assessSubmissionDisclosure("## AI disclosure\nAI was used\n" + row)
		if result.Status != disclosurePending || len(result.FollowUp) == 0 || len(result.Tools) > 0 {
			t.Fatalf("placeholder pair %q received attribution: %+v", row, result)
		}
	}
}

func TestPRTemplateInstructionsAreNotDisclosures(t *testing.T) {
	template, err := os.ReadFile(filepath.Join("..", "..", ".github", "PULL_REQUEST_TEMPLATE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, answer := range []string{"AI was used", "AI was not used"} {
		t.Run(answer, func(t *testing.T) {
			body := strings.Replace(string(template), "- [ ] "+answer+"\n", "- [x] "+answer+"\n", 1)
			result := assessSubmissionDisclosure(body)
			if result.AIUsed == nil || *result.AIUsed != (answer == "AI was used") {
				t.Fatalf("template choice did not parse: %+v", result)
			}
			if answer == "AI was used" && (result.Status != disclosurePending || len(result.Tools) > 0) {
				t.Fatalf("template examples counted as AI disclosure: %+v", result)
			}
			if answer == "AI was not used" && result.Status != disclosureComplete {
				t.Fatalf("template instructions blocked a no-AI disclosure: %+v", result)
			}
		})
	}
}

func TestSeparateHarnessAndModel(t *testing.T) {
	const choice = "### AI disclosure\nAI was used\n"
	const model = "meta/muse-ember-1.1:free"
	for _, details := range []string{
		"### AI disclosure harness\nOpenCode CLI\n### AI disclosure model\n" + model + "\n### AI disclosure details\n",
		"Harness: OpenCode CLI\nModel: " + model + "\n",
	} {
		got := assessSubmissionDisclosure(choice + details + "Harness: Cursor\nModel: model not shown\nUse: reviewed changes")
		want := []declaredToolUse{{Tool: "OpenCode CLI", Model: model}, {Tool: "Cursor", Model: modelNotShown, Use: "reviewed changes"}}
		if got.Status != disclosureComplete || !reflect.DeepEqual(got.Tools, want) {
			t.Fatalf("unexpected disclosure: %+v", got)
		}
	}
	for _, details := range []string{"Harness: Cursor", "Model: model not shown", "Harness: Cursor\nHarness: OpenCode\nModel: example", "### AI disclosure harness\n_No response_\n### AI disclosure model\nexample"} {
		if got := assessSubmissionDisclosure(choice + details); got.Status != disclosurePending || len(got.Tools) != 0 {
			t.Fatalf("unpaired values accepted: %+v", got)
		}
	}
}
