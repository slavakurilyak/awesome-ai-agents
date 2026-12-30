package main

import (
	"regexp"
	"slices"
	"strings"
)

const (
	disclosureComplete   = "complete"
	disclosureMissing    = "missing"
	disclosureIncomplete = "incomplete"
	disclosureReview     = "needs_review"
	modelNotShown        = "model not shown"
	claudeCodeFooter     = "🤖 Generated with [Claude Code](https://claude.com/claude-code)"

	submissionPrep   = `this (?:submission(?: text)?|issue|pull request|pr) was (?:prepared|drafted|written) with `
	agentDescription = `an? AI (?:coding )?(?:assistant|agent)(?: on the [^()]+ team)? \(([^()]+)\)`
	agentModel       = `((?:Claude(?: (?:Opus|Sonnet|Haiku|Fable))?|Gemini|GPT)(?:[ -]\d+(?:\.\d+)*)?)`
)

var (
	disclosureHeading = regexp.MustCompile(`(?i)^(?:#{1,6}\s+)?(?:🤖\s+)?(?:\*\*|__)?AI disclosure( harness| model| details| \(required\))?(?:\*\*|__)?\s*:?(?:\*\*|__)?(?:\s+(.*))?$`)
	markdownHeading   = regexp.MustCompile(`^#{1,6}\s+|^(?:\*\*|__)[^:*]+:?(?:\*\*|__)(?:\s|$)`)
	disclosureBullet  = regexp.MustCompile(`^[-*+]\s+`)
	disclosureChoice  = regexp.MustCompile(`(?i)^(?:\[([ x])\]\s+|dropdown:\s*)?AI was (not )?used(?:[.!]?|,? (?:to|for) [^.!?]*\b(?:submission|issue|pull request|PR)\b[^.!?]*[.!]?)$`)
	assisted          = regexp.MustCompile(`(?i)^(?:yes[.!]?$|(?:yes\W+)?(?:an AI assistant was used\b|I used (?:an? )?AI\b|AI[- ]assisted (?:with|drafting|implementation))|used AI to prepare this contribution: yes\b)`)
	submissionClaim   = regexp.MustCompile(`(?i)^(?:disclosure: [^.]*\. )?` + submissionPrep + `(?:AI assistance\b|(?:the help of )?an AI (?:coding )?assistant\b|AI[.!]?$)`)
	approvedClaim     = regexp.MustCompile(`(?i)(?:^|, and )` + submissionPrep + `AI and (?:approved|reviewed) by [^.!?]+[.!]?$`)
	agentClaim        = regexp.MustCompile(`(?i)^I(?:'m| am) .+, an AI agent\b.*\bthis (?:submission|PR) was prepared by me[.!]?$`)
	explicitUse       = regexp.MustCompile(`(?i)^use:\s*(?:drafted|prepared|wrote|formatted) (?:this|the) (?:submission|issue|pull request|PR)\b`)
	preparedWith      = regexp.MustCompile(`(?i)^prepared with ([^()|]+) \((model not shown)\)\.?$`)
	inlineField       = regexp.MustCompile(`(?i)\.?\s+((?:harness|model|use|details):\s+)`)
	formHeading       = regexp.MustCompile(`\s+(###\s+)`)
	explicitNo        = regexp.MustCompile(`(?i)^(?:no AI was used|I did not use AI)(?: to prepare this (?:submission|issue|pull request|PR))?[.!]?$`)
	negativeUsage     = regexp.MustCompile(`(?i)\b(?:no AI (?:was )?used|did not use AI|not (?:for |to prepare )?(?:this|the) (?:submission|issue|pull request|PR)|AI was not used)\b`)
	modelInProse      = regexp.MustCompile(`(?i)^([^()|:]+) \(((?:Claude (?:Opus|Sonnet|Haiku)|GPT|Gemini)[- ]\d[\w. -]*)\) (?:drafted (?:this|the) (?:submission|PR)|was used to (?:draft|check|prepare))\b`)
	agentDrafted      = regexp.MustCompile(`(?i)^` + agentDescription + ` (?:(?:drafted|prepared|wrote|formatted|opened) (?:this|the) (?:submission|issue|pull request|PR)|read [^!?()]+, and opened this (?:pull request|PR))\b`)
	draftedByAgent    = regexp.MustCompile(`(?i)^(?:this (?:submission(?: text)?|issue|pull request|PR)|(?:[^().!?]+ and )?the text of this submission) (?:was|were) (?:prepared|drafted|written) (?:by|with) ` + agentDescription)
	agentRunsModel    = regexp.MustCompile(`(?i)^([^,]+), running (?:an? )?` + agentModel + `(?: model)?$`)
	modelViaAgent     = regexp.MustCompile(`(?i)^` + agentModel + `, (?:(?:run |running )?through|running as) (?:an? )?([^,]+)$`)
	agentToolName     = regexp.MustCompile(`^\p{Lu}[\p{L}\p{N}.'’_ -]*$`)
	fencedUse         = regexp.MustCompile(`(?i)^AI was used to (?:help )?(?:prepare|draft|write|format|edit) this (?:submission|issue|pull request|PR)[.!]?$`)
	hiddenModelNote   = regexp.MustCompile(`(?i)^model:\s*model not shown\s*\|\s*harness:\s*([^|]+)$`)
	scopedHarness     = regexp.MustCompile(`(?i)^harness:\s*(.+?)\s+\(use:\s*([^()]+)\)\.?$`)
	scopedModel       = regexp.MustCompile(`(?i)\s+/\s+model:\s*`)
	repositoryWork    = regexp.MustCompile(`(?i)^(?:ongoing )?(?:development|documentation|verification|testing|maintenance)(?:(?:,|,? and) (?:development|documentation|verification|testing|maintenance))* of (?:the |this )?(?:repository|project)\.?$`)
)

type submissionDisclosure struct {
	Status string            `json:"status"`
	AIUsed *bool             `json:"ai_used,omitempty"`
	Tools  []declaredToolUse `json:"tools,omitempty"`
	Reason string            `json:"reason,omitempty"`
}

type declaredToolUse struct {
	Tool  string `json:"tool"`
	Model string `json:"model"`
	Use   string `json:"use,omitempty"`
}

func claimsSubmissionUse(text string) bool {
	return submissionClaim.MatchString(text) || approvedClaim.MatchString(text) || agentClaim.MatchString(text)
}

// Only the author's visible statement about this submission can establish
// usage. Never derive it from a tool name, project description or account.
func assessSubmissionDisclosure(body string) submissionDisclosure {
	var yes, no, ambiguous, prose bool
	var rows []string
	for _, line := range disclosureLines(body) {
		text := line.text
		if line.section == "footer" {
			// A footer alone establishes use. It cannot validate an
			// unconfirmed tool and model pair elsewhere in the body.
			if len(rows) == 0 && !prose {
				yes = true
			}
			continue
		}
		if match := disclosureChoice.FindStringSubmatch(text); match != nil {
			switch {
			case match[1] == " ":
				// Unselected template option.
			case match[2] != "":
				no = true
			default:
				yes = true
				no = no || negativeUsage.MatchString(text)
			}
			continue
		}
		if explicitNo.MatchString(text) {
			no = true
			continue
		}
		if negativeUsage.MatchString(text) {
			return submissionDisclosure{Status: disclosureReview, Reason: "Unclear or conflicting answer about AI use."}
		}
		if claimsSubmissionUse(text) || (line.section == "choice" && assisted.MatchString(text)) {
			yes = true
			continue
		}
		if match := preparedWith.FindStringSubmatch(strings.ReplaceAll(text, "`", "")); match != nil {
			yes = true
			rows = append(rows, "Harness: "+match[1], "Model: "+match[2])
			continue
		}
		if tool, model := prosePair(text); tool != "" {
			rows = append(rows, "Harness: "+tool, "Model: "+model)
			continue
		}
		if explicitUse.MatchString(text) {
			yes = true
		}
		if strings.HasPrefix(strings.ToLower(text), "models:") ||
			(isDisclosureField(text) && strings.Contains(text, "|") && !hiddenModelNote.MatchString(text)) {
			ambiguous = true
		}
		// Form details often include plain prose before an optional Use
		// line. Do not treat those sentences as extra tool rows.
		if isDisclosureNote(text) {
			prose = true
			continue
		}
		rows = append(rows, text)
	}

	if no && (yes || len(rows) > 0 || prose) {
		return submissionDisclosure{Status: disclosureReview, Reason: "Conflicting disclosure answers or details."}
	}
	if no {
		used := false
		return submissionDisclosure{Status: disclosureComplete, AIUsed: &used}
	}
	if !yes {
		if len(rows) == 0 && !prose {
			return submissionDisclosure{Status: disclosureMissing}
		}
		return submissionDisclosure{Status: disclosureReview, Reason: "No clear answer about AI use in this submission."}
	}

	return assessToolRows(rows, ambiguous)
}

// Require the agent to be preparing this submission. A model named in a
// description of the project's own development is not submission evidence.
func prosePair(text string) (tool, model string) {
	if match := modelInProse.FindStringSubmatch(text); match != nil {
		return match[1], match[2]
	}
	// Do not pick one agent out of several descriptions on the same line.
	if strings.Count(text, "(") != 1 || strings.Count(text, ")") != 1 {
		return "", ""
	}
	sentence, _, _ := strings.Cut(text, ". ")
	agent := agentDrafted.FindStringSubmatch(sentence)
	if agent == nil {
		agent = draftedByAgent.FindStringSubmatch(sentence)
	}
	if agent == nil {
		return "", ""
	}
	if pair := agentRunsModel.FindStringSubmatch(agent[1]); pair != nil {
		tool, model = pair[1], pair[2]
	} else if pair := modelViaAgent.FindStringSubmatch(agent[1]); pair != nil {
		model, tool = pair[1], pair[2]
	}
	name := strings.ToLower(tool)
	if !agentToolName.MatchString(tool) || strings.HasPrefix(name, "ai ") ||
		strings.Contains(name, " and ") || strings.Contains(name, " or ") {
		return "", ""
	}
	return tool, model
}

func assessToolRows(rows []string, ambiguous bool) submissionDisclosure {
	used := true
	var tools []declaredToolUse
	var incomplete, unnamed bool
	if scoped, ok := submissionTools(rows); ok {
		rows = scoped
	}
	for i := 0; i < len(rows); {
		if note := hiddenModelNote.FindStringSubmatch(rows[i]); note != nil {
			// A correction can refine a product label, never erase a
			// specific model ID or change a different harness.
			if i == len(rows)-1 && len(tools) == 1 && strings.EqualFold(tools[0].Tool, strings.TrimSpace(note[1])) &&
				strings.EqualFold(tools[0].Tool, tools[0].Model+" App") {
				tools[0].Model = modelNotShown
			} else {
				ambiguous = true
			}
			i++
			continue
		}
		tool, consumed, ok := readToolUse(rows[i:])
		i += consumed
		if !ok {
			incomplete = true
			continue
		}
		if ambiguousPair(tool) {
			ambiguous = true
		}
		switch strings.ToLower(tool.Tool) {
		case "ai assistant", "ai coding assistant", "coding assistant", "ai agent":
			unnamed = true
		}
		if !slices.Contains(tools, tool) {
			tools = append(tools, tool)
		}
	}
	if ambiguous {
		return submissionDisclosure{Status: disclosureReview, AIUsed: &used, Reason: "Unclear pairing of tools and models."}
	}
	if unnamed {
		return submissionDisclosure{Status: disclosureIncomplete, AIUsed: &used, Reason: "The AI tool was not named."}
	}
	if incomplete || len(tools) == 0 {
		return submissionDisclosure{Status: disclosureIncomplete, AIUsed: &used, Reason: "Missing tool or matching model."}
	}
	return submissionDisclosure{Status: disclosureComplete, AIUsed: &used, Tools: tools}
}

type disclosureLine struct {
	section string
	text    string
}

// Separate form fields, including answers pasted on the same line as a
// heading. Ignore quoted examples, code and hidden instructions first.
func disclosureLines(body string) []disclosureLine {
	var lines []disclosureLine
	var section string
	visible := visibleMarkdownLines(body)
	for i, line := range visible {
		if line == claudeCodeFooter && i == len(visible)-1 && (i == 0 || !strings.HasSuffix(visible[i-1], ":")) {
			lines = append(lines, disclosureLine{section: "footer", text: line})
			continue
		}
		if strings.HasPrefix(line, "### ") {
			line = formHeading.ReplaceAllString(line, "\n$1")
		}
		for _, part := range strings.Split(line, "\n") {
			if match := disclosureHeading.FindStringSubmatch(part); match != nil {
				section = strings.ToLower(strings.TrimSpace(match[1]))
				if section == "" || section == "(required)" {
					section = "choice"
				}
				part = match[2]
			}
			if part == "" || strings.EqualFold(part, "_No response_") || legacyDisclosureInstructions(part) {
				continue
			}
			plain := strings.ReplaceAll(disclosureBullet.ReplaceAllString(part, ""), "**", "")
			if section == "" && !claimsSubmissionUse(plain) {
				continue
			}
			if markdownHeading.MatchString(part) && !isDisclosureField(plain) &&
				!disclosureChoice.MatchString(plain) && !assisted.MatchString(plain) {
				section = ""
				continue
			}
			if _, use := disclosureField(plain, "Use"); !use && !hiddenModelNote.MatchString(plain) && !scopedHarness.MatchString(plain) {
				plain = inlineField.ReplaceAllString(plain, "\n$1")
			}
			for _, text := range strings.Split(plain, "\n") {
				// An issue form field has one value. Accept labeled lines
				// pasted into that field without adding a second label.
				if section == "harness" || section == "model" {
					if !isDisclosureField(text) {
						text = section + ": " + text
					}
					section = "details"
				}
				lines = append(lines, disclosureLine{section: section, text: text})
			}
		}
	}
	return lines
}

func isDisclosureNote(line string) bool {
	if isDisclosureField(line) || strings.Contains(line, "|") {
		return false
	}
	return strings.HasPrefix(line, "https://") || strings.HasPrefix(line, "🤖 Generated with ") ||
		(strings.Contains(line, " ") && strings.HasSuffix(strings.TrimRight(line, "*"), "."))
}

func isDisclosureField(line string) bool {
	for _, label := range []string{"Harness", "Model", "Use"} {
		if _, ok := disclosureField(line, label); ok {
			return true
		}
	}
	return false
}

func ambiguousPair(tool declaredToolUse) bool {
	return strings.Contains(tool.Model, " / ") || strings.Contains(tool.Model, ", ") ||
		strings.Contains(tool.Tool, ", ") && !strings.Contains(tool.Tool, "(")
}

// A combined issue-form overview can cover both submission and project
// work. Use the detailed rows only when every role is explicit. Never
// match a list of tools to a list of models by position.
func submissionTools(rows []string) ([]string, bool) {
	if len(rows) == 0 || !scopedHarness.MatchString(rows[len(rows)-1]) {
		return nil, false
	}
	var harnesses, models []string
	if !scopedHarness.MatchString(rows[0]) {
		tool, consumed, ok := readToolUse(rows)
		if !ok || !ambiguousPair(tool) || tool.Use != "" {
			return nil, false
		}
		group := strings.ToLower(tool.Tool)
		if _, members, found := strings.Cut(group, " (with "); found {
			group = strings.TrimSuffix(members, ")")
		}
		harnesses = disclosureList(group)
		models = disclosureList(tool.Model)
		rows = rows[consumed:]
	}
	var result []string
	var assigned []string
	for _, row := range rows {
		match := scopedHarness.FindStringSubmatch(row)
		if match == nil {
			return nil, false
		}
		if repositoryWork.MatchString(match[2]) {
			tools, _, _ := strings.Cut(strings.ToLower(match[1]), " coordinated via ")
			assigned = append(assigned, disclosureList(tools)...)
			continue
		}
		pair := scopedModel.Split(match[1], -1)
		if len(pair) != 2 || !explicitUse.MatchString("Use: "+match[2]) {
			return nil, false
		}
		if harnesses != nil && (!slices.Contains(harnesses, strings.ToLower(pair[0])) ||
			!slices.Contains(models, strings.ToLower(pair[1]))) {
			return nil, false
		}
		result = append(result, "Harness: "+pair[0], "Model: "+pair[1], "Use: "+match[2])
		assigned = append(assigned, strings.ToLower(pair[0]))
	}
	for _, name := range harnesses {
		if !slices.Contains(assigned, name) {
			return nil, false
		}
	}
	return result, len(result) > 0
}

func disclosureList(value string) []string {
	names := strings.Split(strings.ReplaceAll(strings.ToLower(value), " and ", ", "), ",")
	for i, name := range names {
		names[i] = strings.TrimSpace(name)
	}
	return slices.DeleteFunc(names, func(name string) bool { return name == "" })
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
	harness, model = clean(harness), strings.TrimSuffix(clean(model), ".")
	if missingDetail(harness) || missingDetail(model) || strings.EqualFold(harness, modelNotShown) {
		return declaredToolUse{}, false
	}
	if strings.EqualFold(model, modelNotShown) || strings.HasPrefix(strings.ToLower(model), modelNotShown+" (") {
		model = modelNotShown
	}
	return declaredToolUse{Tool: harness, Model: model, Use: clean(use)}, true
}

func legacyDisclosureInstructions(line string) bool {
	switch line {
	case "We ask for AI disclosure so the community can understand how submissions were prepared. Projects are evaluated by the same criteria regardless of whether AI helped prepare the submission.",
		"We ask for AI disclosure so the community can understand how submissions were prepared. Projects are judged on their own merits.",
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

// A generic checkbox cannot turn an example into evidence. Only a text
// block directly after a specific use can supply the two labeled fields.
func fencedPair(lines []string) []string {
	if len(lines) != 2 {
		return nil
	}
	harness, model := strings.TrimSpace(lines[0]), strings.TrimSpace(lines[1])
	_, hasHarness := disclosureField(harness, "Harness")
	_, hasModel := disclosureField(model, "Model")
	if !hasHarness || !hasModel {
		return nil
	}
	return []string{harness, model}
}

func visibleMarkdownLines(body string) []string {
	var visible []string
	var fence string
	pairStart := -1
	lines := strings.Split(htmlComment.ReplaceAllString(body, ""), "\n")
	for i, line := range lines {
		content := strings.TrimLeft(line, " ")
		if len(line)-len(content) > 3 || strings.HasPrefix(content, "\t") {
			continue
		}
		content = strings.TrimRight(content, " \t\r")
		if fence != "" {
			if strings.HasPrefix(content, fence) && strings.TrimLeft(content, fence[:1]) == "" {
				if pairStart >= 0 {
					visible = append(visible, fencedPair(lines[pairStart:i])...)
					pairStart = -1
				}
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(content, "```") || strings.HasPrefix(content, "~~~") {
			fence = content[:len(content)-len(strings.TrimLeft(content, content[:1]))]
			if strings.EqualFold(content, fence+"text") && len(visible) > 0 {
				previous := visible[len(visible)-1]
				if previous == strings.TrimSpace(lines[i-1]) && fencedUse.MatchString(previous) {
					pairStart = i + 1
				}
			}
			continue
		}
		if content != "" && !strings.HasPrefix(content, ">") {
			visible = append(visible, content)
		}
	}
	return visible
}
