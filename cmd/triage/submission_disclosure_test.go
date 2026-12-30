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
		name   string
		body   string
		choice string
		tools  []declaredToolUse
		status string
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
			name:   "legacy AI statement without model",
			body:   "**AI disclosure:** Drafted with Claude Code",
			status: disclosureReview,
		},
		{
			name:   "both boxes checked",
			body:   "## AI disclosure (required)\n- [x] AI was used\n- [x] AI was not used\nCursor | model not shown",
			status: disclosureReview,
		},
		{
			name:   "one tool lacks a model",
			body:   "### AI disclosure\nAI was used\n### AI disclosure details\nOpenCode | meta/muse-ember-1.1:free\nCursor",
			choice: "used",
			status: disclosureIncomplete,
		},
		{
			name:   "placeholder model",
			body:   "## AI disclosure (required)\n- [x] AI was used\nCursor | <model>",
			choice: "used",
			status: disclosureIncomplete,
		},
		{
			name:   "no AI declaration contradicts detail",
			body:   "## AI disclosure (required)\n- [x] AI was not used\nCursor | model not shown",
			status: disclosureReview,
		},
		{
			name: "quotes and hidden text cannot supply declaration",
			body: "<!--\n## AI disclosure\nAI was not used\n-->\n" +
				"~~~md\n## AI disclosure\nAI was not used\n~~~\n> ## AI disclosure\n> AI was not used",
			status: disclosureMissing,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(test.body)
			wantStatus := test.status
			if wantStatus == "" {
				wantStatus = disclosureComplete
			}
			if got.Status != wantStatus || (got.Reason != "") != (wantStatus == disclosureIncomplete || wantStatus == disclosureReview) || !reflect.DeepEqual(got.Tools, test.tools) {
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
		if result.Status != disclosureIncomplete || result.Reason == "" || len(result.Tools) > 0 {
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
			if answer == "AI was used" && (result.Status != disclosureIncomplete || len(result.Tools) > 0) {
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
		if got := assessSubmissionDisclosure(choice + details); got.Status != disclosureIncomplete || len(got.Tools) != 0 {
			t.Fatalf("unpaired values accepted: %+v", got)
		}
	}
}

func TestFreeformDisclosure(t *testing.T) {
	for _, test := range []struct {
		name, body, tool, model string
	}{
		{"form with optional explanation", "### AI disclosure\nAI was used\n### AI disclosure harness\nEditor\n### AI disclosure model\nv2\n### AI disclosure details\nI reviewed the draft.\nUse: formatted the listing", "Editor", "v2"},
		{"inline bold labels", "**AI disclosure:** AI was used. **Harness:** Editor. **Model:** v2.\n**Other section**\nHarness: unrelated", "Editor", "v2"},
		{"bulleted text", "## AI disclosure\n- AI was used to prepare this submission.\n- Harness: Editor\n- Model: v2", "Editor", "v2"},
		{"flattened form", "### AI disclosure  AI was used  ### AI disclosure harness  Editor  ### AI disclosure model  v2  ### Suggested category  Tools", "Editor", "v2"},
		{"one field with multiple labels", "### AI disclosure\nAI was used\n### AI disclosure harness\nHarness: Editor\nModel: v2", "Editor", "v2"},
		{"repeated same answer", "AI disclosure: AI was used. Harness: Editor. Model: v2.\n### AI disclosure\nAI was used\nEditor | v2", "Editor", "v2"},
		{"freeform answer", "## AI disclosure\nAI assisted with drafting this issue.\nHarness: Editor\nModel: v2", "Editor", "v2"},
		{"explicit role", "**AI disclosure**\nHarness: Editor\nModel: v2\nUse: drafted this submission", "Editor", "v2"},
		{"hidden model", "## AI disclosure\nPrepared with Editor (model not shown).", "Editor", modelNotShown},
		{"model in sentence", "## AI disclosure\nAI was used\nEditor (GPT-6) drafted this submission.", "Editor", "GPT-6"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(test.body)
			if got.Status != disclosureComplete || got.AIUsed == nil || !*got.AIUsed ||
				len(got.Tools) != 1 || got.Tools[0].Tool != test.tool || got.Tools[0].Model != test.model {
				t.Fatalf("unexpected assessment: %+v", got)
			}
		})
	}
}

func TestDisclosureEvidenceBoundaries(t *testing.T) {
	const yes = "## AI disclosure\nAI was used\n"
	const pair = "Harness: Editor\nModel: v2"
	for _, test := range []struct {
		name, body, status string
	}{
		{"no answer", "## AI disclosure\n_No response_", disclosureMissing},
		{"empty template", "## AI disclosure\n- [ ] AI was used\n- [ ] AI was not used", disclosureMissing},
		{"project mentions", "Editor supports GPT-6.\nHarness: Editor\nModel: v2", disclosureMissing},
		{"project only", "## AI disclosure\nAI was used for the project, not this submission.\n" + pair, disclosureReview},
		{"missing model after prose", yes + pair + "\nI reviewed the draft.\nHarness: Another", disclosureIncomplete},
		{"checked and unchecked", "## AI disclosure\n- [ ] AI was not used\n- [x] AI was used", disclosureIncomplete},
		{"unconfirmed pair", "## AI disclosure\n" + pair, disclosureReview},
		{"unconfirmed agent", "## AI disclosure\nAn AI agent (Editor, running Claude) wrote this issue.", disclosureReview},
		{"conflicting agent", "## AI disclosure\nAI was not used\nAn AI agent (Editor, running Claude) drafted this submission.", disclosureReview},
		{"conflicting block", "## AI disclosure\nAI was used to draft this issue.\n```text\n" + pair + "\n```\nAI was not used", disclosureReview},
		{"ambiguous models", yes + "Harness: Editor\nModel: Gemini / GPT", disclosureReview},
		{"unspecified tool", yes + "Harness: AI coding assistant\nModel: model not shown", disclosureIncomplete},
		{"mixed statements", yes + pair + "\nI did not use AI to prepare this submission.", disclosureReview},
		{"conflicting inline", "AI disclosure: AI was not used. AI was used.", disclosureReview},
		{"unresolved extra tool", yes + pair + "\nHarness: another tool", disclosureIncomplete},
		{"explicit use without details", "This submission was drafted with AI assistance.", disclosureIncomplete},
		{"unavailable model is not unknown", yes + "Harness: Editor\nModel: unknown", disclosureIncomplete},
		{"example only", yes + "~~~text\n" + pair + "\n~~~\n> Editor | v2\n<!-- Editor | v2 -->", disclosureIncomplete},
		{"unrelated fields", yes + "## Project\n" + pair, disclosureIncomplete},
		{"ambiguous inline row", yes + pair + "\nModel: model not shown | Harness: Editor", disclosureReview},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(test.body)
			if got.Status != test.status || len(got.Tools) > 0 || (got.AIUsed != nil && !*got.AIUsed) {
				t.Fatalf("unexpected attribution: %+v", got)
			}
			if test.status == disclosureMissing && got.AIUsed != nil {
				t.Fatal("inferred AI use from missing disclosure")
			}
		})
	}
}

func TestFreeformSubmissionClaims(t *testing.T) {
	const footer = "🤖 Generated with [Claude Code](https://claude.com/claude-code)"
	const claim = "This submission was prepared with the help of an AI assistant."
	for _, test := range []struct {
		name, body, status string
	}{
		{"submission after project work", "Its commits are made with AI coding agents, and this submission was prepared with AI and approved by the project's owner.", disclosureIncomplete},
		{"issue footer", "### Public evidence for current maintainers\n\nRepository owner\n\n" + footer, disclosureIncomplete},
		{"footer after affiliation", "Disclosure: I'm a maintainer.\r\n\r\n" + footer + "\r\n", disclosureIncomplete},
		{"unnamed assistant", "Disclosure: I'm the author. " + claim, disclosureIncomplete},
		{"inline PR declaration", "🤖 AI disclosure: This PR was prepared with AI assistance (ZCode). A human checked the links.", disclosureIncomplete},
		{"project only", "This project was prepared with AI and approved by the owner.", disclosureMissing},
		{"another submission", "Issue #12 states that this submission was prepared with AI assistance.", disclosureMissing},
		{"example", "Example: " + claim, disclosureMissing},
		{"quoted", "> " + claim + "\n> " + footer, disclosureMissing},
		{"hidden", "<!-- " + claim + "\n" + footer + "\n-->", disclosureMissing},
		{"code", "```text\n" + claim + "\n" + footer + "\n```", disclosureMissing},
		{"embedded footer", "The README ends with " + footer, disclosureMissing},
		{"sample footer", "Example footer:\n\n" + footer, disclosureMissing},
		{"nonterminal footer", footer + "\n\n## Project details\nDescription", disclosureMissing},
		{"different destination", "🤖 Generated with [Claude Code](https://example.org/claude-code)", disclosureMissing},
		{"conflicting choice", "## AI disclosure\nAI was not used\n\n" + footer, disclosureReview},
		{"unconfirmed fields", "## AI disclosure\nHarness: Editor\nModel: v2\n\n" + footer, disclosureReview},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(test.body)
			if got.Status != test.status || len(got.Tools) != 0 {
				t.Fatalf("unexpected assessment: %+v", got)
			}
			if test.status == disclosureIncomplete {
				if got.AIUsed == nil || !*got.AIUsed || got.Reason == "" {
					t.Fatalf("expected reported use without attribution: %+v", got)
				}
			} else if got.AIUsed != nil {
				t.Fatalf("inferred AI use: %+v", got)
			}
		})
	}

	body := "## AI disclosure\nAI was used\nHarness: Claude Code\nModel: Claude Opus 5.5"
	if got := assessSubmissionDisclosure(body + "\n\n" + footer); !reflect.DeepEqual(got, assessSubmissionDisclosure(body)) {
		t.Fatalf("footer changed a complete disclosure: %+v", got)
	}
}

func TestSubmissionAgentPairs(t *testing.T) {
	const issue = "### AI disclosure\nAI was used\n### AI disclosure details\n"
	const pr = "## AI disclosure (required)\n- [x] AI was used\n- [ ] AI was not used\n"
	for _, test := range []struct {
		name, body, tool, model string
	}{
		{"model through tool", pr + "An AI agent on the project team (Claude, through Claude Code) read CONTRIBUTING.md, wrote the entry, and opened this PR.", "Claude Code", "Claude"},
		{"model running as worker", issue + "An AI assistant (Claude, running as an Eaon Worker) drafted this submission text from the README.", "Eaon Worker", "Claude"},
		{"agent running model", issue + "The repository research and the text of this submission were prepared with an AI coding agent (Qoder, running Claude). The agent drafted this issue.", "Qoder", "Claude"},
		{"model family", issue + "This submission was prepared by an AI agent (OpenBot, running a Claude model) working for the team.", "OpenBot", "Claude"},
		{"custom bot", issue + "This submission text was prepared by an AI agent (Claude, run through Taskdesk's own growth bot) from the project README.", "Taskdesk's own growth bot", "Claude"},
		{"version preserved", issue + "An AI agent (Editor, running Gemini 4) prepared this issue.", "Editor", "Gemini 4"},
		{"labeled text block", "### AI Disclosure\r\nAI was used to help format this submission.\r\n```text\r\nHarness: Antigravity\r\nModel: Gemini\r\n```\r\n", "Antigravity", "Gemini"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(test.body)
			want := []declaredToolUse{{Tool: test.tool, Model: test.model}}
			if got.Status != disclosureComplete || got.AIUsed == nil || !*got.AIUsed || got.Reason != "" || !reflect.DeepEqual(got.Tools, want) {
				t.Fatalf("unexpected attribution: %+v", got)
			}
		})
	}
}

func TestSubmissionAgentBoundaries(t *testing.T) {
	const yes = "## AI disclosure\nAI was used\n"
	const format = "## AI disclosure\nAI was used to format this submission.\n"
	const pair = "Harness: Editor\nModel: Gemini\n"
	const block = "```text\n" + pair + "```"
	for _, test := range []struct {
		name, body string
	}{
		{"shorthand", yes + "An AI assistant (Antigravity / Gemini) drafted this submission."},
		{"alias", yes + "Claude (Claude Code) drafted this submission."},
		{"no model", yes + "An AI agent (Droid, running Claude Code) wrote this submission."},
		{"unnamed agent", yes + "An AI agent (AI assistant, running Claude) wrote this submission."},
		{"multiple tools", yes + "An AI agent (Claude, through Editor and Builder) wrote this submission."},
		{"multiple models", yes + "An AI agent (Editor, running Claude or Gemini) wrote this submission."},
		{"multiple agents", yes + "An AI agent (Editor, running Claude) drafted this submission with another agent (Builder, running Gemini)."},
		{"project only", yes + "An AI agent (Editor, running Claude) wrote the project README. I drafted this issue."},
		{"example", yes + "For example, an AI agent (Editor, running Claude) drafted this issue."},
		{"unassigned tool", yes + "An AI agent (Editor, running Claude) drafted this issue.\nHarness: Another"},
		{"generic answer", yes + block},
		{"indented example", yes + "    AI was used to format this submission.\n" + block},
		{"hidden example", yes + "<!-- AI was used to format this submission. -->\n" + block},
		{"placeholder", format + "```text\nHarness: Editor\nModel: <model>\n```"},
		{"example block", format + "Example:\n" + block},
		{"code block", format + "```go\n" + pair + "```"},
		{"unterminated block", format + "```text\n" + pair},
		{"extra content", format + "```text\n" + pair + "Example only\n```"},
		{"quoted block", format + "> ```text\n> Harness: Editor\n> Model: Gemini\n> ```"},
		{"unlabeled pair", format + "```text\nEditor\nGemini\n```"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(test.body)
			if got.Status != disclosureIncomplete || got.AIUsed == nil || !*got.AIUsed || len(got.Tools) != 0 {
				t.Fatalf("unexpected attribution: %+v", got)
			}
		})
	}
}

func TestDisclosureClarifications(t *testing.T) {
	const answer = "### AI disclosure\nAI was used\n"
	const overview = "### AI disclosure harness\nWorkspace (with Editor, Builder, and Tester)\n" +
		"### AI disclosure model\nAlpha, Beta, and Gamma\n### AI disclosure details\n"
	const draft = "Harness: Editor / Model: Alpha (Use: drafted this submission from repository documentation)"
	const project = "Harness: Builder and Tester (Use: ongoing development, documentation, and verification of the repository)"
	const app = "Harness: Example App\nModel: Example\nUse: formatted the listing\n"
	const correction = "Model: model not shown | Harness: Example App"
	for _, test := range []struct {
		name, details string
		want          declaredToolUse
	}{
		{"product name clarified by author", app + correction,
			declaredToolUse{"Example App", modelNotShown, "formatted the listing"}},
		{"submission separated from project work", overview + draft + "\n" + project,
			declaredToolUse{"Editor", "Alpha", "drafted this submission from repository documentation"}},
		{"scoped pair alone", draft,
			declaredToolUse{"Editor", "Alpha", "drafted this submission from repository documentation"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(answer + test.details)
			if got.Status != disclosureComplete || got.AIUsed == nil || !*got.AIUsed ||
				len(got.Tools) != 1 || got.Tools[0] != test.want || got.Reason != "" {
				t.Fatalf("unexpected attribution: %+v", got)
			}
		})
	}

	for _, test := range []struct {
		name, body string
	}{
		{"unspecified use", "## AI disclosure\nModel: Example | Harness: Example App"},
		{"different app", answer + app + "Model: model not shown | Harness: Other App"},
		{"specific model", answer + "Harness: Example App\nModel: Example 2.0\n" + correction},
		{"conflicting choice", answer + app + correction + "\nAI was not used"},
		{"unassigned roles", answer + overview + draft},
		{"unassigned extra harness", answer + overview + draft + "\nHarness: Builder (Use: testing of the repository)"},
		{"partial tool name", answer + overview + strings.Replace(draft, "Editor", "Edit", 1) + "\n" + project},
		{"mixed project and submission use", answer + overview + draft + "\nHarness: Builder (Use: testing and submission formatting)"},
		{"model outside overview", answer + overview + strings.Replace(draft, "Alpha", "Delta", 1) + "\n" + project},
		{"parallel lists", answer + "Harness: Editor + Builder\nModel: Alpha / Beta"},
		{"one model for two tools", answer + "Harness: Editor, Builder\nModel: Alpha"},
		{"multiple unpaired models", answer + "Harness: Editor\nModels: Alpha, Beta"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := assessSubmissionDisclosure(test.body)
			if got.Status != disclosureReview || len(got.Tools) > 0 {
				t.Fatalf("ambiguous response received attribution: %+v", got)
			}
		})
	}
}

func TestUnnamedAssistantIsIncomplete(t *testing.T) {
	for _, note := range []string{"Prepared with an AI coding assistant.", "Use: drafting the submission and README"} {
		got := assessSubmissionDisclosure("### AI disclosure\nAI was used\n### AI disclosure harness\nAI coding assistant\n" +
			"### AI disclosure model\nmodel not shown\n### AI disclosure details\n" + note)
		if got.Status != disclosureIncomplete || got.AIUsed == nil || !*got.AIUsed || len(got.Tools) != 0 || got.Reason == "" {
			t.Fatalf("expected reported use without attribution: %+v", got)
		}
	}
}
