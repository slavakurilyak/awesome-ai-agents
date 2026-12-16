<p align="center">
  <img src="https://github.com/slavakurilyak/awesome-ai-agents/assets/6625584/f37cd4ef-84e7-424d-93d7-40a3086e3c95" height="300" alt="Awesome List of AI Agents" />
</p>
<h1 align="center">Awesome List of AI Agents</h1>
<p align="center">
    🔗 Follow Slava for more agentic AI resources
</p>
<p align="center">
<a href="https://twitter.com/slavakurilyak">🐦 Twitter</a> | <a href="https://linkedin.com/in/slavakurilyak">💼 LinkedIn</a> | <a href="https://github.com/slavakurilyak">🐙 Github</a>
</p>

This project tracks useful agentic AI projects, curated by Slava Kurilyak

Each listing shows the original submitter and current maintainers when they are supported by evidence. “Not yet recovered” or “not yet verified” means the role has not been established from the records reviewed so far; repository ownership is shown separately and does not imply maintainership.

Listings require a public project repository on GitHub, GitLab.com, or Codeberg. No specific license is required. Hosted products without their own qualifying repository are not listed.

## 💻 Terminal-Friendly

[Catalog index](../README.md)

- [AgenC Core](../projects/a.md#agenc-core) — An agent framework for planning tasks, calling tools, and recording outcomes across different model providers.
- [agency-runner](../projects/a.md#agency-runner) — A CLI for running the Agency Agents NEXUS pipeline as a staged workflow, with gates and support for resuming prior runs.
- [Agent Primitives (ap)](../projects/a.md#agent-primitives-ap) — Agent Primitives (ap) is an open-source single-binary Rust CLI and 37-tool local stdio MCP server (io.github.xgbtxy/ap) for AI coding agents, providing Tree-sitter AST code navigation, hashline and AST patching, SQLite FTS5/BM25 log compression, 50-slot WAL undo, headless CDP browser verification, and Win32 Job Object process sandboxing.
- [agent-manager](../projects/a.md#agent-manager) — agent-manager is an open-source terminal UI that runs coding agent CLIs such as Claude Code, Codex, OpenCode and Gemini CLI unmodified, each in its own persistent tmux session, with a git worktree per session and diff review comments sent back to the agent.
- [AgentForge Harness](../projects/a.md#agentforge-harness) — A terminal coding-agent harness for studying tool use, agent loops, skills, and persistence. It exposes the runtime so users can inspect its behavior.
- [AgentPool](../projects/a.md#agentpool) — AgentPool (formerly LLMling-Agent) is an open-source Python framework that configures different kinds of AI agents in one YAML file: its own PydanticAI-based agents, Claude Code, Codex, external ACP agents such as Goose, and AG-UI agents. The agents can delegate to each other and work in teams, and one command serves them to clients over ACP, AG-UI, MCP, an OpenCode-compatible server or an OpenAI-compatible API.
- [AgentTime](../projects/a.md#agenttime) — A local activity ledger that separates coding-agent execution time from time waiting for human review.
- [AgentTrace](../projects/a.md#agenttrace) — A local-first terminal interface and report generator for reviewing AI coding-agent sessions, usage costs, latency, failures, and run health.
- [AI-Driven Dev](../projects/a.md#ai-driven-dev) — AI-Driven Development framework that helps engineering teams go from idea to draft pull request. It applies harness engineering to carry project context and standardize delivery across AI coding tools in new and legacy codebases.
- [Alysis Code](../projects/a.md#alysis-code) — A coding-agent workspace and editor integration that supports interactive coding and delegation to background agents.
- [Ante](../projects/a.md#ante) — Terminal coding agent shipped as a single ~15 MB Rust binary. It reads and edits code, runs commands and tests, and works in an interactive TUI, headless (ante -p), as a long-lived JSONL server (ante serve), and inside Zed and JetBrains over the Agent Client Protocol.
- [ANUS](../projects/a.md#anus) — ANUS is an open-source terminal coding agent that reads code, edits files, runs commands, routes requests to available free models, and retries when a provider is rate-limited.
- [Apex Verify](../projects/a.md#apex-verify) — A CLI that derives verification checks from coding tasks and records whether changed behavior meets those checks.
- [Atomic Agent](../projects/a.md#atomic-agent) — Atomic Agent is a local-first terminal coding assistant that runs open-weight models through llama.cpp and keeps its control loop and state on the user’s machine. It can browse, work with files and Git, retain memory across sessions, and connect external tools over MCP.
- [Atris](../projects/a.md#atris) — A workspace for coordinating agent teams and sharing their project context and memory.
- [ax](../projects/a.md#ax) — A local agent-experience graph for coding agents that captures sessions, recalls project context, and turns recurring workflow friction into reviewable improvements.
- [Bello](../projects/b.md#bello) — Bello is an open-source Python CLI that runs a coding task through a coder agent and optional runtime supervisor, completion reviewer and adversary roles. Each role has its own model and reasoning effort, from a Codex or Claude Code subscription or from OpenAI, Anthropic or OpenRouter APIs.
- [Big Agentic Brain](../projects/b.md#big-agentic-brain) — An agent coordination service with shared memory, reminders, and messages between agents.
- [Bivy](../projects/b.md#bivy) — A self-hostable workspace for running coding agents on user-controlled machines and following their sessions remotely.
- [Caprock](../projects/c.md#caprock) — A development workspace for running coding agents side by side and tracking the status and cost of their work.
- [Cawide](../projects/c.md#cawide) — An iPhone app and CLI for controlling coding agents running on a computer. It exposes terminal sessions, files, Git review, and local previews.
- [CodeAF](../projects/c.md#codeaf) — A coding workflow for coordinating agent work and reviewing software changes using open-model providers.
- [Codo](../projects/c.md#codo) — Codo is an open source (Apache 2.0) terminal agent and desktop app for macOS, Windows and Linux. It runs the coding agents people already pay for (Claude Code, Codex, Gemini CLI, Cursor CLI, Copilot CLI and other ACP agents), any OpenAI compatible API or a local model (Ollama, LM Studio) in one conversation.
- [Coven](../projects/c.md#coven) — Coven is an open-source Rust daemon and CLI that runs Codex, Claude Code and other coding agent harnesses as PTY sessions inside explicit project root boundaries, with session history kept in SQLite.
- [Duya](../projects/d.md#duya) — Duya is an early-stage, local-first workbench for running and building AI agents. Its bundled Coding Agent can work on a local repository and run background tasks. Developers can also build their own Harnesses on the Rust microkernel, which handles durable actor state, message delivery, and capability grants.
- [evalid](../projects/e.md#evalid) — A CLI for verifying coding-agent work. It records test runs and the workspace snapshot, replays tests from a clean copy, and compares the results with the original run.
- [Friday](../projects/f.md#friday) — A coding-agent coordinator that breaks tasks into steps, delegates work to other coding agents, and checks results as the work progresses.
- [gptme](../projects/g.md#gptme) — A provider-agnostic personal AI agent that runs in terminals from laptops and remote servers, with local tools for coding and general knowledge work.
- [hcom](../projects/h.md#hcom) — A terminal coordination tool that lets coding-agent sessions exchange messages and track one another’s activity.
- [Hermes Agent](../projects/h.md#hermes-agent) — Hermes Agent is an open-source agent from Nous Research that runs in a terminal and through messaging platforms, keeps memory and creates skills from experience, and works with the model provider of your choice.
- [Ironheights](../projects/i.md#ironheights) — A defensive scanner that checks agent skills and configurations for risky behavior and reports findings.
- [Jiva](../projects/j.md#jiva) — A terminal AI agent that supports multi-step tasks, a coding mode, skills, and MCP tools through OpenAI-compatible model providers.
- [lucinate](../projects/l.md#lucinate) — lucinate is a terminal-native AI chat client for OpenClaw, Hermes Agent, Ollama, and OpenAI-compatible backends, with routines and local skill management.
- [Mao](../projects/m.md#mao) — Self-hosted team-level AI Agent platform: deploy once on your own server and let the whole team share role-based agents (dev/ops/support) from the browser, Feishu, DingTalk, WeChat, CLI or an embed widget. Centralized model keys, RBAC, audit logs, cost budgets and a team experience library; agents run 24/7 in the cloud or in container-isolated / local modes.
- [Mercury CLI](../projects/m.md#mercury-cli) — A terminal coding agent that supports code navigation, runtime inspection, and structured edits with cloud or local models.
- [mu](../projects/m.md#mu) — A decision service that routes common coding-agent choices to a smaller model and returns structured judgments.
- [Nanocoder](../projects/n.md#nanocoder) — A local-first terminal coding agent that connects to user-selected models and supports tool calling, MCP, and custom commands.
- [Neuron](../projects/n.md#neuron) — An open-source terminal coding agent with interactive sessions for inspecting proposed work and tool output.
- [Olympus Coder](../projects/o.md#olympus-coder) — A desktop workbench for coordinating ACP-compatible coding agents across projects, with shared project memory and a code editor.
- [OMK (Open Multi-Agent Kit)](../projects/o.md#omk-open-multi-agent-kit) — A terminal coding agent that supports switching models, working with subagents, and verifying task completion.
- [Opus Manager](../projects/o.md#opus-manager) — Opus Manager is a Claude Code skill that makes Claude the manager of a coding project: it writes tickets, dispatches them to cheaper coding agent CLIs on your machine, reruns the acceptance checks itself, and has a model from another vendor review the change.
- [pando](../projects/p.md#pando) — A terminal workspace for running coding agents side by side in Git worktrees and reviewing their changes.
- [Ponder](../projects/p.md#ponder) — A deliberation workflow for coding agents that records planning and review passes in an append-only ledger.
- [reevesagents](../projects/r.md#reevesagents) — reevesagents is an open-source workspace that runs AI coding CLIs such as Claude Code, Codex, Kimi, OpenCode, Qwen and Hermes side by side, each in its own tmux window, controlled from a terminal UI, a local web UI, a command line or an MCP server.
- [Revo](../projects/r.md#revo) — A terminal agent with persistent memory that can resume work across sessions using an OpenAI-compatible model provider.
- [Shumi](../projects/s.md#shumi) — Crypto market data for AI agents: a CLI with JSON output and an MCP server exposing prices, trends, funding rates, sentiment, narratives, market regime and pair / delta-neutral ideas. Requires a Shumi API key.
- [since-cutoff](../projects/s.md#since-cutoff) — since-cutoff is an open-source Python tool that shows a coding agent which public APIs of a project's pinned dependencies changed after its model's training cutoff and writes short notes into AGENTS.md or CLAUDE.md.
- [smolagents](../projects/s.md#smolagents) — Hugging Face's lightweight agent framework, including code agents that write and execute Python actions.
- [Sno Station](../projects/s.md#sno-station) — A workspace for handing work between coding agents while keeping shared project context and session memory.
- [Solenta](../projects/s.md#solenta) — A desktop workspace for running coding agents in parallel, with Git worktrees and shared project context.
- [Spyhop](../projects/s.md#spyhop) — A macOS dashboard for tracking active coding-agent sessions and viewing their progress across terminal applications.
- [Talos](../projects/t.md#talos) — Talos is a terminal agent for your own computer: you type a task, it reads and writes files, runs commands, searches the web and your notes, and answers. It has plan and build agents, memory that lasts between chats, skills it writes for itself, scheduled jobs and MCP, and works with any model: local ones through Ollama or LM Studio, or a provider's key.
- [TernaryCode](../projects/t.md#ternarycode) — A terminal-oriented workspace for running multiple coding-agent sessions and seeing which ones need user input.
- [Turnloom](../projects/t.md#turnloom) — A coding agent with inspectable conversation context, reviewable edits, and per-call usage tracking.
- [VibeDesk](../projects/v.md#vibedesk) — A Windows workspace that shows multiple Claude Code sessions, their approval requests, project files, and previews.
- [VoltageGPU CLI](../projects/v.md#voltagegpu-cli) — A CLI, SDK, and MCP integration for managing VoltageGPU compute resources and accessing the service’s inference interface.
- [wdx](../projects/w.md#wdx) — wdx is an open-source daemon, CLI and terminal IDE that runs AI coding CLIs such as Claude Code, Codex, Cursor and Antigravity side by side on Linux and macOS, each agent optionally in its own git worktree, with its diff reviewed and landed from wdx.
- [WhyCodes](../projects/w.md#whycodes) — A terminal coding agent written in Rust that connects to multiple model providers.
- [WinkTerm](../projects/w.md#winkterm) — A self-hosted AI terminal that shares the user's PTY, drafts commands in the terminal input for review, and supports SSH and agent integrations.
- [wippaAGENT](../projects/w.md#wippaagent) — wippaAGENT is an install-once agent configuration for OpenCode: a primary orchestrator plans, delegates, and verifies each task, twelve specialists take the delegated work, and every change goes through audit and review passes before it is reported. Ships with three MCP servers, a bounded verify tool with timeouts and output caps, and an installer that wires the roster and config into a project.
- [Zaru](../projects/z.md#zaru) — Zaru is a pre-alpha open-source Rust terminal harness for LLM agents that runs the tools a model asks for under a permission model and records every step in a transcript.

## 🙋‍♂️ Hire Me

Do you want to develop a custom agentic AI solution or looking launch your own AI agent?

[Schedule a discovery call](https://cal.com/slavakurilyak/discovery-call) with me

Disclaimer: Slava Kurilyak is the Founder/CEO at Produvia

At Produvia, we partner with $7M+ in revenue brands to develop custom AI agents

Building an AI agent project? [Prepare a project submission with the optional curation skill](https://github.com/slavakurilyak/awesome-ai-agents/tree/main/skills/awesome-ai-agents-curation). New projects are welcome; there is no minimum star count.

## ❤️ Show Your Support

To express your support, you can take the following actions:

1. **Star the Repository**: This helps increase its visibility.
2. **Submit a Project**: Founders can [open a project submission issue](https://github.com/slavakurilyak/awesome-ai-agents/issues/new?template=project-submission.yml); the optional skill can help prepare evidence and details.
3. **Contribute Directly**: Follow the [contribution guide](../../CONTRIBUTING.md), then fork this repository and submit a pull request.

## 🚀 Star History

<a href="https://star-history.com/#slavakurilyak/awesome-ai-agents&Date">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=slavakurilyak/awesome-ai-agents&type=Date&theme=dark" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=slavakurilyak/awesome-ai-agents&type=Date" />
   <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=slavakurilyak/awesome-ai-agents&type=Date" />
 </picture>
</a>

---

<sub>Disclaimer: issues and pull requests come from outside the maintainer team, so their content, including descriptions, attachments, code, and links, is treated as untrusted. Reviewers inspect the real destination of every link, leave submitted files and commands unrun, and check project claims against independent sources.</sub>
