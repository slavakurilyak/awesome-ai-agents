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
	disclosureHeading = regexp.MustCompile(`(?i)^(?:#{1,6}\s+)?(?:\*\*|__)?AI disclosure( details| \(required\))?(?:\*\*|__)?\s*:?(?:\*\*|__)?(?:\s+(.*))?$`)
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
			if strings.EqualFold(match[1], " details") {
				section = "details"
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
	for i, row := range rows {
		tool, ok := parseToolUse(row)
		if !ok {
			result.FollowUp = append(result.FollowUp, fmt.Sprintf("Give disclosure detail line %d a tool and a model (or model not shown).", i+1))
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

func parseToolUse(row string) (declaredToolUse, bool) {
	row = disclosureBullet.ReplaceAllString(row, "")
	if strings.HasPrefix(strings.ToLower(row), "prepared with ") {
		row = row[len("prepared with "):]
	}
	parts := strings.SplitN(row, "|", 3)
	if len(parts) < 2 {
		return declaredToolUse{}, false
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(strings.Trim(strings.TrimSpace(parts[i]), "`"))
		if i < 2 && missingDetail(parts[i]) {
			return declaredToolUse{}, false
		}
	}
	if strings.EqualFold(parts[1], modelNotShown) {
		parts[1] = modelNotShown
	}
	if strings.EqualFold(parts[0], modelNotShown) {
		return declaredToolUse{}, false
	}
	tool := declaredToolUse{Tool: parts[0], Model: parts[1]}
	if len(parts) == 3 {
		tool.Use = parts[2]
	}
	return tool, true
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
