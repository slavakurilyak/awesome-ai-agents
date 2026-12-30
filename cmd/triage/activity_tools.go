package main

import "strings"

// Only curated labels enter public output. Never interpolate contributor text,
// links, account identifiers or endpoint names into generated Markdown.
func harnessLabel(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "codex", "openai codex", "codex cli", "codex desktop app", "codex macos app", "codex app", "openai codex cli":
		return "Codex"
	case "claude code", "claude code cli", "claude code desktop app", "claude code (desktop app)", "claude code (claude desktop app)":
		return "Claude Code"
	case "antigravity", "google antigravity", "antigravity ide", "antigravity cli", "antigravity cli/app", "google antigravity (agy cli)":
		return "Antigravity"
	case "muse", "muse browser agent", "muse (browser agent)", "muse (agent session)", "muse browser":
		return "Muse"
	case "cursor", "cursor cloud agents":
		return "Cursor"
	case "opencode", "opencode cli":
		return "OpenCode"
	case "github copilot", "github copilot cli":
		return "GitHub Copilot"
	case "gemini app", "gemini web":
		return "Gemini app"
	case "gemini cli":
		return "Gemini CLI"
	case "openclaw":
		return "OpenClaw"
	case "hermes agent", "hermes agent (hermes kanban worker)":
		return "Hermes Agent"
	case "deepseek harness", "deepseek harness (dsh)":
		return "DeepSeek Harness"
	case "grok bot":
		return "Grok Bot"
	case "chatgpt":
		return "ChatGPT"
	case "orca", "orca cli", "orca (claude code / claude agent sdk)":
		return "Orca"
	case "t3 code", "t3 code (antigravity)":
		return "T3 Code"
	case "pi", "pi coding agent", "pi coding agent (automated worker on a self-hosted linux host)":
		return "Pi"
	default:
		return "Other"
	}
}

func modelLabel(raw string) (string, string) {
	if strings.EqualFold(raw, modelNotShown) {
		return "Not shown", "Not shown"
	}
	if strings.ContainsAny(raw, "|/+") {
		return "Other", "Other"
	}
	name, _, _ := strings.Cut(strings.ToLower(raw), " (")
	name = strings.NewReplacer("-", " ", ".", " ").Replace(name)
	for _, suffix := range []string{" xhigh", " high", " medium", " low"} {
		name = strings.TrimSuffix(name, suffix)
	}
	if name == "opus 5 5" {
		name = "claude opus 5 5"
	}
	for _, label := range []string{
		"Claude Opus 5", "Claude Opus 5.5", "Claude Opus 5.6", "Claude Sonnet 5.5", "Claude Fable 5.1", "Claude Fable 5.2", "Claude Haiku 5.5",
		"GPT 6", "GPT 6.1 Sol", "GPT 6.3 Astra", "GPT 5.6 Luna",
		"Gemini 4", "Gemini 4 Argon", "Gemini 4 Hydrogen", "Gemini 4 Neon", "Gemini Carbon", "Gemini Neon", "Gemini Helium", "Gemini 4 Carbon",
		"Muse Spark", "Muse Wonder", "Muse Ember 1.1 Free", "Grok 4.7", "DeepSeek V4", "DeepSeek Flash", "DeepSeek V4 Flash", "DeepSeek V4.1 Flash", "GLM 5.3 Flash", "MAI Code 2.1",
	} {
		if strings.ReplaceAll(strings.ToLower(label), ".", " ") == name {
			family, _, _ := strings.Cut(label, " ")
			return family, strings.Replace(label, "GPT ", "GPT-", 1)
		}
	}
	switch name {
	case "claude":
		return "Claude", "Claude (unspecified)"
	case "gemini":
		return "Gemini", "Gemini (unspecified)"
	case "deepseek v4 1 flash 1214":
		return "DeepSeek", "DeepSeek V4.1 Flash"
	}
	return "Other", "Other"
}

func (p *period) countDisclosure(d submissionDisclosure) {
	if p.Harness == nil {
		panic("uninitialized harness counts")
	}
	if p.Pairs == nil {
		panic("uninitialized pair counts")
	}
	switch d.Status {
	case disclosureMissing:
		p.Missing++
		return
	case disclosureIncomplete:
		p.Incomplete++
		return
	case disclosureComplete:
		// Only complete declarations contribute to rankings.
	default:
		p.NeedsReview++
		return
	}
	if !*d.AIUsed {
		p.NoAI++
		return
	}
	p.AI++
	// A submission may use several tools or the same pair for multiple tasks.
	harnesses, models, families, pairs := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, tool := range d.Tools {
		h := harnessLabel(tool.Tool)
		family, m := modelLabel(tool.Model)
		harnesses[h], models[m], families[family], pairs[h+" / "+m] = true, true, true, true
	}
	for k := range harnesses {
		p.Harness[k]++
	}
	for k := range models {
		p.Models[k]++
	}
	for k := range families {
		p.Families[k]++
	}
	for k := range pairs {
		p.Pairs[k]++
	}
}
