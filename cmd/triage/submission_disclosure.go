package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	disclosureComplete = "complete"
	disclosurePending  = "needs_follow_up"
	modelNotShown      = "model not shown"
)

var (
	disclosureHeading = regexp.MustCompile(`(?i)^(?:#{1,6}\s+)?(?:\*\*|__)?AI disclosure( harness| model| details| \(required\))?(?:\*\*|__)?\s*:?(?:\*\*|__)?(?:\s+(.*))?$`)
	markdownHeading   = regexp.MustCompile(`^#{1,6}\s+`)
	disclosureChoice  = regexp.MustCompile(`(?i)^(?:(?:[-*+]\s+)?\[([ x])\]\s+)?(AI was (?:not )?used)[.!]?$`)
	disclosureBullet  = regexp.MustCompile(`^[-*+]\s+`)
)

type submissionDisclosure struct {
	Status   string            `json:"status"`
	AIUsed   *bool             `json:"ai_used,omitempty"`
	Tools    []declaredToolUse `json:"tools,omitempty"`
	FollowUp []string          `json:"follow_up,omitempty"`
}

type declaredToolUse struct {
	Tool  string `json:"tool"`
	Model string `json:"model"`
	Use   string `json:"use,omitempty"`
}

// assessSubmissionDisclosure reads the author's response in the issue or PR
// body. Scanner and account signals cannot supply or complete a declaration.
func assessSubmissionDisclosure(body string) submissionDisclosure {
	var section string
	var choices []bool
	var rows []string
	for _, line := range visibleMarkdownLines(body) {
		if match := disclosureHeading.FindStringSubmatch(line); match != nil {
			section = "choice"
			if field := strings.TrimSpace(strings.ToLower(match[1])); field == "details" || field == "harness" || field == "model" {
				section = field
			}
			line = strings.TrimSpace(match[2])
		} else if markdownHeading.MatchString(line) {
			section = ""
		}
		if section == "" || line == "" || strings.EqualFold(line, "_No response_") || legacyDisclosureInstructions(line) {
			continue
		}
		if match := disclosureChoice.FindStringSubmatch(line); section == "choice" && match != nil {
			if match[1] != " " {
				choices = append(choices, strings.EqualFold(match[2], "AI was used"))
			}
			continue
		}
		if section == "harness" || section == "model" {
			line = section + ": " + line
		}
		rows = append(rows, line)
	}

	result := submissionDisclosure{Status: disclosurePending}
	if len(choices) != 1 {
		if len(choices) == 0 {
			result.FollowUp = []string{"Select whether AI was used to prepare this submission."}
		} else {
			result.FollowUp = []string{"Select exactly one AI disclosure answer."}
		}
		return result
	}
	result.AIUsed = &choices[0]
	if !choices[0] {
		if len(rows) > 0 {
			result.FollowUp = []string{"Confirm the no-AI answer or update it and provide the tool and model details."}
			return result
		}
		result.Status = disclosureComplete
		return result
	}
	if len(rows) == 0 {
		result.FollowUp = []string{"List each tool and its model (or model not shown)."}
		return result
	}

	var tools []declaredToolUse
	for i := 0; i < len(rows); i++ {
		lineNumber := i + 1
		tool, consumed, ok := readToolUse(rows[i:])
		i += consumed - 1
		if !ok {
			result.FollowUp = append(result.FollowUp, fmt.Sprintf("Give disclosure detail line %d a Harness and matching Model (or model not shown).", lineNumber))
			continue
		}
		if !slices.Contains(tools, tool) {
			tools = append(tools, tool)
		}
	}
	if len(result.FollowUp) == 0 {
		result.Status = disclosureComplete
		result.Tools = tools
	}
	return result
}

// readToolUse consumes one labeled pair or a legacy pipe-delimited row.
func readToolUse(rows []string) (declaredToolUse, int, bool) {
	harness, labeled := disclosureField(rows[0], "Harness")
	if !labeled {
		for _, label := range []string{"Model", "Use"} {
			if _, orphan := disclosureField(rows[0], label); orphan {
				return declaredToolUse{}, 1, false
			}
		}
		tool, ok := parseToolUse(rows[0])
		return tool, 1, ok
	}
	if len(rows) < 2 {
		return declaredToolUse{}, 1, false
	}
	model, paired := disclosureField(rows[1], "Model")
	if !paired {
		return declaredToolUse{}, 1, false
	}
	var use string
	consumed := 2
	if len(rows) > 2 {
		if description, present := disclosureField(rows[2], "Use"); present {
			use = description
			consumed++
		}
	}
	tool, ok := validatedToolUse(harness, model, use)
	return tool, consumed, ok
}

func parseToolUse(row string) (declaredToolUse, bool) {
	row = disclosureBullet.ReplaceAllString(row, "")
	if strings.HasPrefix(strings.ToLower(row), "prepared with ") {
		row = row[len("prepared with "):]
	}
	parts := strings.SplitN(row, "|", 3)
	if len(parts) < 2 {
		return declaredToolUse{}, false
	}
	var use string
	if len(parts) == 3 {
		use = parts[2]
	}
	return validatedToolUse(parts[0], parts[1], use)
}

func disclosureField(row, label string) (string, bool) {
	key, value, found := strings.Cut(disclosureBullet.ReplaceAllString(row, ""), ":")
	return strings.TrimSpace(value), found && strings.EqualFold(strings.TrimSpace(key), label)
}

func validatedToolUse(harness, model, use string) (declaredToolUse, bool) {
	clean := func(value string) string {
		return strings.TrimSpace(strings.Trim(strings.TrimSpace(value), "`"))
	}
	harness, model = clean(harness), clean(model)
	if missingDetail(harness) || missingDetail(model) || strings.EqualFold(harness, modelNotShown) {
		return declaredToolUse{}, false
	}
	if strings.EqualFold(model, modelNotShown) {
		model = modelNotShown
	}
	return declaredToolUse{Tool: harness, Model: model, Use: clean(use)}, true
}

func legacyDisclosureInstructions(line string) bool {
	switch line {
	case "We ask for AI disclosure so the community can understand how submissions were prepared. Projects are evaluated by the same criteria regardless of whether AI helped prepare the submission.",
		"Select exactly one option. If you used AI to prepare this pull request, list the tools and explain how you used them.":
		return true
	}
	return false
}

func missingDetail(value string) bool {
	normalized := strings.TrimSpace(strings.Trim(value, "*_`"))
	switch strings.TrimSuffix(strings.ToLower(normalized), ".") {
	case "", "-", "—", "?", "n/a", "none", "unknown", "no response", "tool", "model",
		"ai was used", "ai was not used", "declined", "refused", "not disclosed", "not shown":
		return true
	}
	return strings.HasPrefix(value, "<") && strings.HasSuffix(value, ">")
}

func visibleMarkdownLines(body string) []string {
	var visible []string
	var fence string
	for _, line := range strings.Split(htmlComment.ReplaceAllString(body, ""), "\n") {
		content := strings.TrimLeft(line, " ")
		if len(line)-len(content) > 3 || strings.HasPrefix(content, "\t") {
			continue
		}
		content = strings.TrimRight(content, " \t\r")
		if fence != "" {
			if strings.HasPrefix(content, fence) && strings.TrimLeft(content, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(content, "```") || strings.HasPrefix(content, "~~~") {
			fence = content[:len(content)-len(strings.TrimLeft(content, content[:1]))]
			continue
		}
		if content != "" && !strings.HasPrefix(content, ">") {
			visible = append(visible, content)
		}
	}
	return visible
}
