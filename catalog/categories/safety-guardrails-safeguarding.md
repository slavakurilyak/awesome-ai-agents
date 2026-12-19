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

## 🛡️ Safety Guardrails (Safeguarding)

[Catalog index](../README.md)

- [aaf-gate](../projects/a.md#aaf-gate) — A deterministic policy gate for agent runtimes. It checks tool calls against rules and limits, provides a kill switch, and records decisions in an audit log.
- [AEGIS by 100monkeys.ai](../projects/a.md#aegis-by-100monkeysai) — A self-hosted orchestrator that provisions isolated agent runtimes and applies policies to their execution. The 100monkeys.ai team publishes its official GitHub mirror from Carbon Forge.
- [Aegis Shellguard](../projects/a.md#aegis-shellguard) — Shell policy hooks for coding agents that pause recognized destructive commands for approval and take a best-effort snapshot for rollback.
- [Agent Express](../projects/a.md#agent-express) — A minimalist TypeScript middleware framework for building AI agents with composable guards, model routing, memory, testing, and observability.
- [Agent Signal](../projects/a.md#agent-signal) — Starter projects for pausing agent workflows before sensitive tool calls and resuming after human approval.
- [Agent Stack](../projects/a.md#agent-stack) — A set of small, single-purpose libraries that improve reliability in production LLM agents through tool validation, network controls, trace tests, context fitting, structured output checks, and usage budgets.
- [Agent Trust Stack MCP Server](../projects/a.md#agent-trust-stack-mcp-server) — An MCP server for AI agents providing cryptographic activity provenance, chain integrity checks, agent identity verification, and reputation tools.
- [agent-bound](../projects/a.md#agent-bound) — Open-source TypeScript access control framework for Model Context Protocol (MCP) servers implementing Android-style declarative permissions inspired by the AgentBound research paper (arXiv:2510.21236).
- [AgentStamp](../projects/a.md#agentstamp) — An agent identity and trust platform providing signed credentials, registry discovery, reputation scoring, and verification tools.
- [ai-tool-guard](../projects/a.md#ai-tool-guard) — Open-source TypeScript policy enforcement middleware (@dortort/ai-tool-guard) for Vercel AI SDK tool calls (supporting AI SDK v4–v7 and Zod v3–v4). Wraps tools in a composable 7-stage execution pipeline covering heuristic prompt-injection detection, argument validation (Zod, allowlists/denylists, PII scanning), rule-based and external policy evaluation.
- [AIActGuard](../projects/a.md#aiactguard) — AIActGuard provides EU AI Act compliance middleware for agentic AI, with audit trails, risk classification, and human-approval gates integrated into existing agent frameworks, plus tools for drafting supporting documentation.
- [AKF](../projects/a.md#akf) — An AI-native file format and toolchain for carrying provenance, evidence, and verification metadata with files.
- [APort Agent Guardrails](../projects/a.md#aport-agent-guardrails) — APort Agent Guardrails evaluates tool actions before execution and applies configurable authorization policies for agent frameworks, including OpenClaw.
- [Authsome](../projects/a.md#authsome) — A local credential broker for AI agents that stores credentials in an encrypted vault and injects them through a local HTTPS proxy, keeping raw secrets away from agent processes.
- [Browser Agent Blueprint](../projects/b.md#browser-agent-blueprint) — A set of browser-agent skills and examples covering session isolation, retries, and recovery.
- [Corellis](../projects/c.md#corellis) — An OpenClaw-based multi-agent workforce framework with shared team memory, goal decomposition, fleet learning, task management, and approval workflows.
- [Creance](../projects/c.md#creance) — A React component library for inspecting agent runs, reviewing changes, and responding to approval requests.
- [CryptoGuard](../projects/c.md#cryptoguard) — A pre-transaction safety hook for AI agents that assesses crypto contract and token risks using security-oracle data and bytecode analysis.
- [CybeDefend](../projects/c.md#cybedefend) — A defensive source-code scanning workflow that lets coding agents request security checks and review findings.
- [Cycles](../projects/c.md#cycles) — A self-hosted runtime authority for AI agents that enforces budgets, risk limits, and tool-action policies before execution through a concurrency-safe reservation lifecycle.
- [Deedglass](../projects/d.md#deedglass) — A policy and verification layer for agent actions that checks which operations are allowed and compares reported changes with stored records.
- [EchoOS](../projects/e.md#echoos) — A voice-native runtime that connects speech-to-speech models to MCP services and can require a spoken confirmation before write actions.
- [Farna Control](../projects/f.md#farna-control) — A platform for coordinating agent delivery workflows with human approvals and evaluation gates.
- [Guardrails](../projects/g.md#guardrails) — Guardrails is a Python framework for building reliable AI applications, offering Input/Output Guards to detect and mitigate risks, along with structured data generation from large language models (LLMs)
- [Guidance](../projects/g.md#guidance) — The text describes 'guidance,' a programming paradigm that enhances control and efficiency in model generation by allowing for constraints like regex and CFGs, integrating stateful control, and offering a simplified interface for complex generation scenarios
- [Hermes Plant](../projects/h.md#hermes-plant) — The open-source Hermes Plant MCP server connects agents to action safety and commerce assurance services for shell, Git, SQL, deployment, and x402 workflows.
- [HVTracker](../projects/h.md#hvtracker) — An open-source trust registry that aggregates public evidence about AI agents and MCP servers, with project comparisons, score history, and machine-readable data.
- [INAM Protocol](../projects/i.md#inam-protocol) — A protocol for checking agent work-history receipts and verifying eligibility before a configured payment is made.
- [Ironheights](../projects/i.md#ironheights) — A defensive scanner that checks agent skills and configurations for risky behavior and reports findings.
- [jes](../projects/j.md#jes) — jes is an open-source guardrails library for checking agent inputs, retrieved content, tool calls, tool results, and responses for prompt injection, jailbreaks, and sensitive-data leaks.
- [k8s4claw](../projects/k.md#k8s4claw) — A Kubernetes operator for deploying and managing AI agent runtimes, with bounded self-healing that keeps LLMs out of the cluster's workload write path.
- [leaktap](../projects/l.md#leaktap) — Offline MIT-licensed Rust CLI and terminal UI that helps developers secure local AI coding agent setups (Claude Code, Codex CLI, Cursor, Gemini CLI, Windsurf, Cline, Continue, Aider, Antigravity CLI, and local MCP servers).
- [LedgerGuard](../projects/l.md#ledgerguard) — A policy layer for agent access to Postgres that logs actions and can require human approval for selected changes.
- [llm-api-purity-check](../projects/l.md#llm-api-purity-check) — Open-source (MIT), zero-dependency Node.js 18+ CLI and cross-platform Agent Skill (aiapipk-check) that lets coding agents (Claude Code, Codex CLI, Cursor, Gemini CLI, Antigravity) and developers audit third-party LLM API proxies, gateways, and relays locally before routing production or agent sessions through them.
- [LumioAgentSpec](../projects/l.md#lumioagentspec) — LumioAgentSpec is an MIT-licensed, spec-driven multi-agent development and adversarial review framework for coding agents (Claude Code, Codex, OpenCode, and DeepSeek Harness / DSH).
- [Mandare](../projects/m.md#mandare) — A budget-control layer that tracks agent spending and applies configured limits.
- [MCP Config Guard](../projects/m.md#mcp-config-guard) — Zero-dependency MIT-licensed security and reliability linter CLI, GitHub Action (SARIF 2.1.0), and VS Code/Cursor extension that audits MCP server configurations (mcp.json, Claude Desktop, Cursor, VS Code, Windsurf) and AI agent instruction files (AGENTS.md.cursorrules, CLAUDE.md) against 16 deterministic rules.
- [NeMo Guardrails](../projects/n.md#nemo-guardrails) — NeMo Guardrails is an open-source toolkit facilitating the integration of programmable guardrails, essential for steering and safeguarding AI agents' conversational outputs, into large language model-based applications
- [Nexus-Agent](../projects/n.md#nexus-agent) — Nexus-Agent is an autonomous software-engineering agent with a self-healing execution loop, AST pre-validation, persistent rollback, and terminal and web interfaces.
- [Nobulex](../projects/n.md#nobulex) — An open-source gateway for AI agents acting on financial data: verifies supporting evidence, evaluates a bounded policy, returns PERMIT, BLOCK, or ESCALATE, and emits a hash-chained receipt.
- [Okto-Nexus](../projects/o.md#okto-nexus) — Okto-Nexus is a local-first MCP coordination hub for multi-agent teams, with durable messaging, atomic handoffs, governance controls, and human approval.
- [Okto-Pulse](../projects/o.md#okto-pulse) — Okto-Pulse is a local-first SDLC workbench for AI coding teams, with structured project artifacts, governance gates, validation rules, and MCP tools.
- [Openbuy](../projects/o.md#openbuy) — Openbuy is a TypeScript SDK plus a self-hostable dashboard that decides whether an AI agent can pay a merchant. On each checkout request it verifies the buying agent signature, reads ACP and AP2 checkout and mandate data, and applies the merchant spending guardrails to return allow, ask the buyer, or reject.
- [OpenLeads](../projects/o.md#openleads) — OpenLeads is an open-source sales workspace that an AI agent can run inside limits it cannot talk its way past. Over MCP an agent finds people at companies from free public sources, verifies addresses, reads buying signals such as hiring and new sites, drafts emails, and works lists, tasks, and sequences.
- [orno](../projects/o.md#orno) — orno is a Rust CLI and GitHub Action that runs LLM agent loops under a runtime contract written in YAML. Each agent node gets hard limits on iterations, the tools it may call (builtins, MCP tools, subagents), effects (mutations, network access, allowed and blocked domains), and resources (total tokens, tool calls, subagent depth).
- [Predict-then-Compile](../projects/p.md#predict-then-compile) — Predict-then-Compile compiles a versioned YAML policy against a typed risk record of an AI agent action and returns a deterministic intervention plus the rules that fired. A perception head maps an agent trajectory to severity, harm domains, and risk drivers.
- [PrivacyScrubber MCP Server](../projects/p.md#privacyscrubber-mcp-server) — An MCP server that detects and redacts personally identifying information and secrets before text is shared with an agent.
- [Provared](../projects/p.md#provared) — A permission and receipt layer for recording which agent operations were authorized and what occurred during execution.
- [Quilzo](../projects/q.md#quilzo) — A self-hosted control plane for agent tasks that provides action approvals and records activity for auditing.
- [Ration](../projects/r.md#ration) — Ration is an agentic multi-tenant spend controller for AI agents. A platform issues Airwallex cards to customers against expected deposits, and an LLM driven agent decides whether and how much to bridge fund a card when a deposit is late, inside a deterministic rule envelope with reserve floor checks, velocity caps, and tenant scoped idempotency.
- [Recued](../projects/r.md#recued) — A self-hosted gateway that gives agents scoped tools for connected accounts while keeping credentials in the gateway and requiring approvals for configured actions.
- [Ringwall](../projects/r.md#ringwall) — Ringwall is an open-source, local runtime guardrail that checks an AI agent's shell, file and MCP tool calls against a local policy before they run and blocks denied calls. It fails closed, redacts secrets in denial logs, and writes every decision to a hash-chained, signed receipt journal that ringwall verify checks offline. It runs without a cloud service, account or LLM call, works with Claude Code through a PreToolUse hook, and works with other agents that route tool calls through ringwall check.
- [SafetyCard](../projects/s.md#safetycard) — An agent plugin that checks MCP servers and agent tools for safeguards and produces a report for reviewing their configuration.
- [SAGE](../projects/s.md#sage) — Persistent, consensus-validated memory infrastructure for AI agents, with confidence scoring and natural memory decay.
- [ScriptKitty](../projects/s.md#scriptkitty) — Keeps the old copy of each file before it is changed or deleted, on the same machine, so sudo sk back can put a folder back after an AI coding agent deletes or rewrites it. It is not an agent itself; it sits under agents. You, or the agent, run sk back <bookmark or time> after a bad run, and it names any file it could not put back.
- [Sentience Governor](../projects/s.md#sentience-governor) — A local runtime governance layer that checks agent actions against declared intent and records decisions for review.
- [SidClaw](../projects/s.md#sidclaw) — An agent governance platform that intercepts tool calls for policy checks, human approval, and auditable traces.
- [Sipar](../projects/s.md#sipar) — A programming language and runtime for agent workflows that applies rules to how untrusted inputs reach model and tool calls.
- [Squidbrake](../projects/s.md#squidbrake) — A change-control layer for agent actions that applies allow, approve, or block rules and records decisions in a linked audit log.
- [SteerPlane](../projects/s.md#steerplane) — A runtime policy layer for monitoring agent actions and applying configurable guardrails.
- [Submilli](../projects/s.md#submilli) — A runtime for executing agent-authored code with explicit controls over tool and resource access.
- [SUNGLASSES](../projects/s.md#sunglasses) — SUNGLASSES is an open-source local input firewall for AI agents that scans text and files for prompt injection, credential leaks and data exfiltration, and reports both what it matched and what it could not read.
- [TealTiger](../projects/t.md#tealtiger) — An open-source security and governance SDK for AI applications, providing deterministic policy enforcement, guardrails, cost tracking, and audit evidence.
- [Verified Action Protocol](../projects/v.md#verified-action-protocol) — An execution layer that journals planned agent actions, verifies side effects, and reconciles the recorded state before retrying.
- [vulnify-examples](../projects/v.md#vulnify-examples) — Runnable SDK examples that show how to check and review proposed agent tool calls before execution.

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
