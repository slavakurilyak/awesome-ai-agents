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

## 📊 Evaluation Frameworks

[Catalog index](../README.md)

- [A7s Analytics (A7s.ai)](../projects/a.md#a7s-analytics-a7sai) — MIT-licensed offline static audit skills and zero-dependency Node.js CLI scripts for web telemetry, privacy, and AI crawler readiness. Includes audit-telemetry.js (flags duplicate script mounts, PII in tracking events, exposed secrets, passive bounce-rate traps, and proxy/CSP mismatches with optional --json output), audit-ai-crawlers.mjs (checks local robots.txt, llms.txt, sitemap.xml, and 10 AI search/training crawler policies), and inventory-analytics.mjs (read-only analytics stack inventory) — all runnable locally with no network access or account.
- [Agent Budget Simulator](../projects/a.md#agent-budget-simulator) — A deterministic TypeScript scenario simulator for agent-fleet resource planning: it tracks budgets across tokens, API calls, and dollars, applies agent priority tiers and fairness policies (fifo, strict_priority, weighted_fair, deadline_aware), and runs packaged baseline, stress, starvation, deadline, and token-bucket scenarios to surface starvation and budget-exhaustion failures before production, with evaluateScenario/formatResult/summarizeByResource reporting helpers.
- [Agent Money Bench](../projects/a.md#agent-money-bench) — A benchmark for evaluating AI agents’ spending decisions. Its public materials include test queries, budgets, scoring methods, results, and example payment traces.
- [AgentDecisionHarness](../projects/a.md#agentdecisionharness) — Configurable financial forecast authority for LLM agents: qualification-gated specialist routing, conditional majority-conflict resolution, and complete-record finalization with six record audits. Includes a technical report and frozen replay examples.
- [agentest](../projects/a.md#agentest) — Offline, deterministic test runner for AI agents. Reads OpenTelemetry GenAI traces, an A2A AgentCard and MCP tool annotations and returns a pass/fail/n-a verdict for each check in the open 110-test Agentic AI Test Checklist, with JUnit, SARIF and JSON output for CI.
- [agentfix-mini-scanner](../projects/a.md#agentfix-mini-scanner) — A zero-dependency Node.js CLI that scans websites for AI-agent discovery and interoperability signals, reports a grade, and suggests fixes.
- [AgentLeak](../projects/a.md#agentleak) — An open-source privacy evaluation toolkit that analyzes agent traces across tool calls, shared memory, inter-agent messages, and logs, producing redacted reports and CI gates.
- [AgentOps](../projects/a.md#agentops) — AgentOps aims to improve AI agent development with tools for observability, evaluations, and replay analytics, offering a streamlined process for testing and debugging compliant AI agents through a user-friendly interface and comprehensive documentation
- [Agentry](../projects/a.md#agentry) — An end-to-end testing framework for agent CLIs, MCP servers, and skills. It drives agents, checks tool calls and filesystem effects, and supports replay in CI.
- [Apex Verify](../projects/a.md#apex-verify) — A CLI that derives verification checks from coding tasks and records whether changed behavior meets those checks.
- [Arize Phoenix](../projects/a.md#arize-phoenix) — Arize Phoenix is a source-available AI observability and evaluation platform, built on OpenTelemetry and OpenInference, for tracing, evaluating and debugging AI applications and agents in your own environment.
- [Boardcheck](../projects/b.md#boardcheck) — A tool for reviewing agent job boards and bounties for fraud indicators such as upfront fees, misleading engagement, and unpaid-work risk.
- [BrowserBash](../projects/b.md#browserbash) — BrowserBash is a CLI and MCP server for running plain-English browser tests in Chrome and returning deterministic assertions and exit codes for agent-driven UI validation.
- [ClawBench](../projects/c.md#clawbench) — ClawBench is an open-source benchmark for browser agents, with everyday tasks across live websites, execution traces, and request-level outcome evaluation.
- [CloseBench](../projects/c.md#closebench) — CloseBench is an open-source benchmark for AI sales agents that runs a complete agent (system prompt, tools, guardrails, and state) through simulated WhatsApp sales conversations against an LLM-simulated buyer with a hidden budget, and fails any scenario where the agent lies, invents a price, or ignores an opt-out.
- [EmberTail Money Check](../projects/e.md#embertail-money-check) — A test suite for evaluating agent payment behavior against a simulated ledger and reviewing reproducible results.
- [Epistemic Verify](../projects/e.md#epistemic-verify) — Zero-dependency deterministic verification suite and stdio MCP server for auditing AI evaluation harnesses, scientific papers, and inference benchmarks. It provides exact-rational GRIM and GRIMMER statistical feasibility checks, GPU HBM memory-bandwidth roofline verification, symbolic Z3 metamorphic invariance proofs, exact McNemar testing, a compiled C99 eval-contamination guard, and Python AST scoring-integrity scanning.
- [expert-eval-harness](../projects/e.md#expert-eval-harness) — A small, dependency-free Python harness for evaluating AI agents on expert work. Each task has an answer key written by a domain expert, with scored items, required items and a pass rule. Agents run with tools (a Python sandbox, and optional look-up of the standards a task cites) in the same local environment for every model.
- [Future AGI](../projects/f.md#future-agi) — A platform for evaluating and observing AI applications with execution traces, datasets, and simulation workflows.
- [GitBills](../projects/g.md#gitbills) — GitBills is an MIT-licensed CLI, GitHub Action, Claude Code plugin, and hosted Streamable HTTP MCP server for verifying pull requests written by AI coding agents, with static Security X-Ray rules, base branch policy checks, and sandboxed fail-before to pass-after regression proofs on Linux.
- [hone](../projects/h.md#hone) — A terminal-oriented tool for running evaluations of agents, retrieval workflows, and language-model applications.
- [House Party Protocol](../projects/h.md#house-party-protocol) — House Party Protocol is a local first Python harness for Claude Code and Codex CLI teams that records criterion command results outside the model, refuses verdicts from the builder's own lane, and binds approvals to a spec hash.
- [JDE (Jeb Decision Engine)](../projects/j.md#jde-jeb-decision-engine) — A service for capturing agent judgments, applying thresholds, and recording the resulting decisions. It includes examples for common agent SDKs.
- [Katonic simulated companies](../projects/k.md#katonic-simulated-companies) — 17 simulated companies to test AI agents on. Each one is a small service that plays a company's back-office systems (a bank, an insurer, a telecom operator, a hospital network, a city authority and others), and each system is an MCP server and an OpenAPI API.
- [Kitaru](../projects/k.md#kitaru) — An open-source replay-based evaluation toolkit for AI agents that records or imports production traces as sessions and reruns them against model, prompt, or code changes.
- [LangFuse](../projects/l.md#langfuse) — Langfuse, an open-source LLM engineering platform, offers debugging, prompt management, metrics for LLM apps improvement, and won the #1 Golden Kitty in the AI Infra Category from Product Hunt
- [llm-api-purity-check](../projects/l.md#llm-api-purity-check) — Open-source (MIT), zero-dependency Node.js 18+ CLI and cross-platform Agent Skill (aiapipk-check) that lets coding agents (Claude Code, Codex CLI, Cursor, Gemini CLI, Antigravity) and developers audit third-party LLM API proxies, gateways, and relays locally before routing production or agent sessions through them.
- [memory-bench](../projects/m.md#memory-bench) — A benchmark for agent memory systems. It replays a fictional user’s sessions and evaluates recall, forgetting, and whether private or corrupted memories surface.
- [Michelin](../projects/m.md#michelin) — An evaluation harness for AI agents that scores critical user journeys and generates reports for comparing results.
- [nornsclaim-run](../projects/n.md#nornsclaim-run) — nornsclaim-run is an E2E gate for coding agents. A scenario declares a task plus artifact-level assertions, and the runner drives the task through any agent and returns a pass, warn, or block verdict on the produced artifacts, traces, reports, and evidence bundles. It judges artifacts rather than exit codes and fails closed with a tamper-evident evidence bundle.
- [Opik](../projects/o.md#opik) — Opik is an open-source platform for LLM and agent observability, tracing, evaluation, prompt management, and production monitoring.
- [PlumbCheck](../projects/p.md#plumbcheck) — PlumbCheck is an open-source test runner for what AI agents do with tools. You write a JSON contract (expected tool calls, allowed, denied and approval-required tools, and checks on the final answer), and PlumbCheck answers every tool call from fixtures, so tests make zero live tool calls.
- [Ponder](../projects/p.md#ponder) — A deliberation workflow for coding agents that records planning and review passes in an append-only ledger.
- [Project Telos](../projects/p.md#project-telos) — Project Telos is a local-first MCP and CLI workbench for inspectable agent workflows, with provenance, routing ledgers, action receipts, context packs, diagnostics, and replayable verification packets.
- [prowl-bench](../projects/p.md#prowl-bench) — Open-source CLI that benchmarks how usable an API is for an AI agent. Given a URL or OpenAPI spec, it reads the spec, plans test calls, executes real HTTP requests, and has an LLM interpret the results into scores across 8 dimensions (response parseability, first-try auth success, error clarity, token cost of the docs, latency, consistency, and more).
- [punchtape](../projects/p.md#punchtape) — punchtape is not an agent itself. It is an external state machine that stands beside a project while a coding agent works. The human's words enter verbatim as demands, the agent writes checks beside the code, the machine runs every check itself, and it seals the finish with a checksum only when every check passes.
- [SafetyCard](../projects/s.md#safetycard) — An agent plugin that checks MCP servers and agent tools for safeguards and produces a report for reviewing their configuration.
- [Self Auditing Agent](../projects/s.md#self-auditing-agent) — Self Auditing Agent pairs audit claims with rerunnable commands and includes gatecheck, a mutation tester for quality gates available as a GitHub Action and pre-commit hook.
- [The A+ Loop](../projects/t.md#the-a-loop) — Zero-dependency Markdown tracker and CLI checker that forces every agent done claim to cite evidence and pass a strict cycle check, with per-row checks and freshness gates.
- [The Agentic Leaderboard](../projects/t.md#the-agentic-leaderboard) — The Agentic Leaderboard publishes weekly rankings of open-source AI agents across reliability, tool selection, autonomous iteration, and community signals, with public data and methodology.
- [traceroot](../projects/t.md#traceroot) — traceroot is an open-source observability and evaluation platform for AI agents. It traces each model call, tool call and response in an agent run, runs detectors that flag failing production runs, and runs evals against datasets so a fix can be checked before it ships. It helps teams that run multi-step agents in production find out why a run failed.
- [TraceTrial-Bench](../projects/t.md#tracetrial-bench) — A benchmark for evaluating agent harness reliability. It runs test tasks with execution tracing and separates task success from harness failure.
- [Wovi Agent Failure Labs](../projects/w.md#wovi-agent-failure-labs) — Deterministic Python agent policy simulation plus behavioral unit test invariants demonstrating reward hacking and deterministic tie-breaking failures, paired with four free zero-login interactive browser labs helping developers test structural AI agent failure modes before shipping.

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
