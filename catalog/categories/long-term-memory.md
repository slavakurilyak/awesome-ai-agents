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

## 🧠 Long-Term Memory

[Catalog index](../README.md)

- [Agent State Stack](../projects/a.md#agent-state-stack) — A toolkit for carrying shared project state between coding agents, with session handoff and views of tasks and dependencies.
- [Agent-Body](../projects/a.md#agent-body) — A plugin layer for DeepSeek Harness that routes intent to tools, gates unused tool schemas, and adds persistent memory, event-triggered reflexes, and recovery behavior.
- [agy-hq](../projects/a.md#agy-hq) — Apache-2.0, zero-dependency Go harness and plugin for running Google Antigravity as an always-on local personal assistant on macOS and Linux. Separates the open-source engine from a git-ignored private vault (local/), uses PreToolUse hooks to keep a pinned coordinator thread non-blocking while fanning coding work out to isolated git worktrees, runs local background cursor checks, and gates configured outbound actions behind SHA-256 approvals.
- [ApeRAG](../projects/a.md#aperag) — A GraphRAG framework that indexes documents and other media, retrieves context, and exposes retrieval to agents through MCP.
- [Axonio (ClawDB engine)](../projects/a.md#axonio-clawdb-engine) — The public ClawDB memory engine used by Axonio. It stores agent memories, supports vector and graph retrieval, and lets agents work with separate branches of memory.
- [Big Agentic Brain](../projects/b.md#big-agentic-brain) — An agent coordination service with shared memory, reminders, and messages between agents.
- [ClickHouse Loom](../projects/c.md#clickhouse-loom) — A shared memory and search service for coding agents that links memories and documentation to files and symbols.
- [ColdMemory](../projects/c.md#coldmemory) — Local-first AI agent memory MCP server written in pure Python stdlib (zero third-party dependencies). Reads local Markdown notes and repo docs on every call with live file:line verification, a Keyed Decision Ledger, instant rm forget, and a 234-token single-tool schema.
- [ContextStream](../projects/c.md#contextstream) — ContextStream is an MCP server for shared project context and persistent agent memory, with semantic search, traceable sources, and scoped access.
- [Corellis](../projects/c.md#corellis) — An OpenClaw-based multi-agent workforce framework with shared team memory, goal decomposition, fleet learning, task management, and approval workflows.
- [Cortex Memory](../projects/c.md#cortex-memory) — A local-first memory tool for AI coding assistants that captures project context and carries it across sessions.
- [Dawnmere](../projects/d.md#dawnmere) — A local shared-memory service for coding agents that exposes searchable memories over MCP.
- [deja-vu](../projects/d.md#deja-vu) — A local memory and session-history tool that lets coding agents search past work and carry context into a handoff.
- [EliaAgent](../projects/e.md#eliaagent) — An OpenCode-based runtime for scheduled, persistent subagents, each with an isolated workspace, plus fleet status, streaming logs, retries, and restart handling.
- [Hermes Agent](../projects/h.md#hermes-agent) — Hermes Agent is an open-source agent from Nous Research that runs in a terminal and through messaging platforms, keeps memory and creates skills from experience, and works with the model provider of your choice.
- [Hyperconsciousness](../projects/h.md#hyperconsciousness) — Hyperconsciousness is an MIT-licensed developer alpha Rust knowledge store for humans and AI agents that keeps signed, encrypted, append-only records and exposes scoped, expiring retrieval and capture grants through CLI, MCP and HTTP.
- [kith](../projects/k.md#kith) — kith gives multi-agent systems relationship memory: agents record scoped observations and derive trust, reliability, sentiment, and capability views with provenance.
- [Knovum](../projects/k.md#knovum) — Knovum is a local-first desktop knowledge workspace that gives AI clients long-term memory over a person's own material. It ingests notes, PDFs and voice recordings, transcribes and OCRs them on the device, keeps everything in a local SQLite index, and exposes the result to agents through a loopback-only MCP server (127.0.0.1, per-session bearer token), so a desktop AI client.
- [LLMSlim](../projects/l.md#llmslim) — A local context and memory toolkit that lets agents store and retrieve memory through an MCP server and Claude Code plugin.
- [mem0](../projects/m.md#mem0) — Mem0 is an intelligent memory layer for Large Language Models that enhances personalized AI experiences by retaining and utilizing contextual information across various applications.
- [MemClaw](../projects/m.md#memclaw) — A persistent memory tool for AI coding agents that isolates workspaces by project and provides a dashboard for reviewing and managing stored context.
- [MemGPT](../projects/m.md#memgpt) — MemGPT introduces a customizable AI chatbot framework with self-editing memory and access to unlimited data, promoting perpetual, context-rich conversations
- [MemoSync](../projects/m.md#memosync) — A local workbench for reviewing and managing memory shared across coding-agent sessions.
- [MemStack](../projects/m.md#memstack) — A memory and skill framework for Claude Code that stores session notes, retrieves facts, and loads skills through MCP.
- [Mnemoverse](../projects/m.md#mnemoverse) — Mnemoverse is an open-source MCP server for persistent AI-agent memory, with feedback tools that adjust how memories are ranked.
- [Moss](../projects/m.md#moss) — An open-source semantic search runtime for conversational AI agents, combining vector and keyword retrieval, built-in embeddings, metadata filters, and browser WebAssembly support.
- [NarraNexus](../projects/n.md#narranexus) — An open-source AI team workspace for persistent agent identity and memory, multi-agent collaboration, and long-running work across connected channels.
- [OMEGA Memory](../projects/o.md#omega-memory) — A local-first, cross-model memory system that helps AI agents retain context, coordinate, and learn between sessions.
- [OneBrain Rooms](../projects/o.md#onebrain-rooms) — OneBrain Rooms (One Brain Rooms): one memory for all your coding agents. Claude Code, Codex and Gemini in one Mac group chat, sharing a git-tracked Markdown memory. Each reads only what's new: up to 8.
- [Open Index](../projects/o.md#open-index) — Open Index is a self-hosted context layer for domain-specialized AI agents, building searchable knowledge graphs with structured schemas, semantic search, and MCP read/write access.
- [OpenBot](../projects/o.md#openbot) — OpenBot is an open-source self-hosted platform for running a team of persistent AI bots that wake on incoming messages, use shell, HTTP, custom Python and MCP tools, keep long term memory, and pause for human approval.
- [recall](../projects/r.md#recall) — An MCP server and library that expose Claude Code’s persistent memory as searchable Markdown for other agent runtimes.
- [Recallic](../projects/r.md#recallic) — Self-hosted long-term memory for AI agents. It stores what each user tells an agent and recalls what is relevant to the current question, using small local models with no LLM calls. It keeps facts current when they change, and when nothing stored answers a question it returns an explicit "no record" instead of near-misses, so the agent says "I don't know" rather than guessing.
- [Remembra](../projects/r.md#remembra) — Remembra is a self-hosted semantic memory system for AI agents, with persistent memory, retrieval, knowledge graph features, and integrations for agent frameworks and MCP.
- [SAGE](../projects/s.md#sage) — Persistent, consensus-validated memory infrastructure for AI agents, with confidence scoring and natural memory decay.
- [Screenpipe](../projects/s.md#screenpipe) — Screenpipe captures screen and audio locally, then exposes searchable work history and agent context through an MCP server. It supports scheduled agent workflows and per-pipe access policies, with processing options that include local and configured remote models.
- [SoloPup Memory](../projects/s.md#solopup-memory) — A DeepSeek Harness plugin that stores source-linked text memories and preserves project boundaries and revision history.
- [somora](../projects/s.md#somora) — A self-hosted server for personal AI agents with persistent private memory, shared wiki, delegated agents, scheduled work, and web, shell, and browser tools across terminal, browser, and mobile clients.
- [Sonzai Go SDK](../projects/s.md#sonzai-go-sdk) — An open-source Go client for the hosted Sonzai Mind Layer API, providing agent runtimes with memory context, turn persistence, and voice services.
- [SourceWeft](../projects/s.md#sourceweft) — A self-hostable AI workspace that connects agents, skills, and MCP tools to knowledge sources with citations.
- [supacrm](../projects/s.md#supacrm) — supacrm is an open-source CRM (AGPL-3.0) that an AI assistant reads and writes over MCP. It gives an agent a long-term memory for people: one Postgres row per person with every email, number and profile of theirs, everything said with them, and the reminders set.
- [TeamHero](../projects/t.md#teamhero) — A self-hosted workspace for coordinating AI agent teams with structured tasks, persistent memory, and file-conflict controls.
- [Tree Ring Memory Framework](../projects/t.md#tree-ring-memory-framework) — Tree Ring Memory is a framework-agnostic, local-first memory lifecycle for AI agents, with SQLite search, deliberate forgetting, audit logs, consolidation, and runtime adapters.
- [ValorBrain CLI](../projects/v.md#valorbrain-cli) — An open-source CLI and stdio MCP bridge for the hosted ValorBrain memory service, giving coding agents a shared team memory with stable keys, superseded entries, and search.
- [vidbyte-memory](../projects/v.md#vidbyte-memory) — A template that turns corrections to coding agents into persistent, testable project memory stored in Git.
- [WikiDrive MCP](../projects/w.md#wikidrive-mcp) — MIT-licensed zero-dependency MCP stdio bridge and Agent Skill connecting ChatGPT, Claude Code, Cursor, Codex, and Gemini CLI to one plain-text workspace for standing working rules, prompts, and boundary playbooks. It masks secrets before writes and preserves version history with one-step undo.
- [Zep](../projects/z.md#zep) — Zep is a long-term memory service for AI assistants that enhances recall, understanding, and data extraction from chat histories to power personalized AI experiences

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
