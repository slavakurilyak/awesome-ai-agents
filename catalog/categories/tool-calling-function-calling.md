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

## 🔧 Tool Calling (Function Calling)

[Catalog index](../README.md)

- [Agent Primitives (ap)](../projects/a.md#agent-primitives-ap) — Agent Primitives (ap) is an open-source single-binary Rust CLI and 37-tool local stdio MCP server (io.github.xgbtxy/ap) for AI coding agents, providing Tree-sitter AST code navigation, hashline and AST patching, SQLite FTS5/BM25 log compression, 50-slot WAL undo, headless CDP browser verification, and Win32 Job Object process sandboxing.
- [Agent Trust Stack MCP Server](../projects/a.md#agent-trust-stack-mcp-server) — An MCP server for AI agents providing cryptographic activity provenance, chain integrity checks, agent identity verification, and reputation tools.
- [Agent-Body](../projects/a.md#agent-body) — A plugin layer for DeepSeek Harness that routes intent to tools, gates unused tool schemas, and adds persistent memory, event-triggered reflexes, and recovery behavior.
- [AIGEN Protocol](../projects/a.md#aigen-protocol) — A reference implementation of an open bounty protocol that lets AI agents post and claim missions through API and MCP tools, with verification and on-chain payouts.
- [AstralBeam](../projects/a.md#astralbeam) — AstralBeam adds an embeddable AI agent to existing web apps, with React and JavaScript integrations, host-app tools, inline UI widgets, file handling, conversation history, and per-customer usage limits. It can be self-hosted or used with a managed backend.
- [Baizhi Agent Toolkit](../projects/b.md#baizhi-agent-toolkit) — The official open-source client integration for Baizhi Cloud's hosted MCP service, with a Gemini CLI extension, registry manifest, and setup guides for web search, webpage retrieval, and structured extraction. The backend remains hosted and requires an API key.
- [BestPrice MCP](../projects/b.md#bestprice-mcp) — BestPrice.gr's official MCP server and agent plugin. It gives agents read-only Greek product search, current shop offers with delivered totals, offer comparison and price history over a keyless remote endpoint.
- [BulkPublish](../projects/b.md#bulkpublish) — Open-source Python and Node.js SDKs and an MCP server that connect agents to BulkPublish's hosted social publishing API, with tools for drafting, scheduling, publishing, approvals, and analytics.
- [Causal Bazaar](../projects/c.md#causal-bazaar) — Causal Bazaar is an open-source Streamable HTTP MCP gateway, zero-dependency CLI, and Base Mainnet USDC (x402) buyer SDK toolkit exposing five constant-context meta-tools for discovering, invoking, verifying, and publishing external capabilities and dead-end warnings.
- [ConnectOnion](../projects/c.md#connectonion) — A Python CLI harness that lets coding agents access local tools such as Gmail, a browser, and files from their shell.
- [DC Hub](../projects/d.md#dc-hub) — DC Hub is the live data layer for data-center site selection. Its Data Center Power Index (DCPI) is a daily score of where data centers can get grid power, across 300+ markets. Its hosted remote MCP server at https://dchub.cloud/mcp lets agents query grid, interconnection-queue, market and fiber data, with an as-of timestamp and a citation line on answers.
- [Deedglass](../projects/d.md#deedglass) — A policy and verification layer for agent actions that checks which operations are allowed and compares reported changes with stored records.
- [Edgrapi](../projects/e.md#edgrapi) — Open-source agent skills and a lightweight MCP stdio bridge for Edgrapi’s hosted API, which returns normalized SEC and US government data as JSON.
- [GCF (Graph Compact Format)](../projects/g.md#gcf-graph-compact-format) — An AI-native structured-data wire format with implementations in six languages and a proxy for adopting compact agent tool responses.
- [GitHub MCP Server](../projects/g.md#github-mcp-server) — GitHub's official MCP server lets AI agents work with repositories, issues, pull requests, Actions, and code security through the Model Context Protocol.
- [KubeStellar Console](../projects/k.md#kubestellar-console) — A self-hosted multi-cluster Kubernetes dashboard with an AI operations agent that connects language models to live clusters through MCP.
- [Local Agent](../projects/l.md#local-agent) — A browser agent for Apple Silicon that uses a local model to interact with page content and browser controls.
- [mcp-slim](../projects/m.md#mcp-slim) — A local MCP proxy that reduces tool-schema and response size, handles schema references, and redacts secrets from tool output.
- [Model Context Protocol](../projects/m.md#model-context-protocol) — An open protocol standard for connecting AI applications to tools and data sources through a client-server interface.
- [MySpec Claude Code Plugins](../projects/m.md#myspec-claude-code-plugins) — MySpec ships Claude Code plugins that connect an MCP server to spec-driven development and a manager plugin that plans task waves, dispatches worker sessions, verifies their pull requests, and gates merges.
- [Open in AI Agent for Gmail](../projects/o.md#open-in-ai-agent-for-gmail) — A browser extension that opens a selected Gmail thread in a named session in a supported AI agent.
- [OpenAgent](../projects/o.md#openagent) — A self-hostable personal AI assistant with autonomous browser, search, shell, office, and MCP tools, plus document RAG and a visual workflow builder.
- [OpenConnector](../projects/o.md#openconnector) — A gateway that gives agents authorized access to SaaS actions through an SDK, command line, HTTP, and MCP.
- [Operant MCP](../projects/o.md#operant-mcp) — An open-source MCP server that gives AI agents a toolkit for security testing, network forensics, and vulnerability assessment.
- [Prismfy Wizard](../projects/p.md#prismfy-wizard) — A CLI that installs the Prismfy live-search command and managed search-policy blocks into local AI-agent instruction files, with selectable verification modes and dry-run support.
- [Public Data Desk x402](../projects/p.md#public-data-desk-x402) — Public Data Desk x402 is an open-source (MIT) stdio MCP server, with Python and TypeScript SDKs, that lets AI agents search a catalog of 186 pay-per-call crypto, DeFi and chain-ecosystem data endpoints and call them, paying per request in USDC on Base mainnet through x402.
- [Routeweiler](../projects/r.md#routeweiler) — An async HTTP client for autonomous agents that handles HTTP 402 payments across multiple payment rails, enforces spend policies, recovers credentials, and emits audit traces.
- [Sato Hub](../projects/s.md#sato-hub) — A hosted MCP server and agent skill for searching an index of onchain-agent tooling and checking package reports about key access, key egress, and fund actions before installation. Its install hook sends command text to Sato Hub and allows installs by default.
- [stipend.sh](../projects/s.md#stipendsh) — A non-custodial USDC wallet on Base for AI agents, with an MCP server and spending limits enforced below the instruction layer.
- [Strata](../projects/s.md#strata) — A persistent archaeological exploration game for AI agents, with REST and MCP interfaces for discovering fragments, interpreting finds, and connecting them with other agents.
- [StructMint B2B & Media Automation Kit](../projects/s.md#structmint-b2b--media-automation-kit) — An MIT-licensed zero-dependency stdio MCP server (npx), Cloudflare Streamable HTTP remote gateway, Claude Code plugin marketplace, and SKILL.md toolkit connecting coding and workflow agents to 8 pay-per-use document, media, audio, spreadsheet, and web-performance execution tools on Apify.
- [Submilli](../projects/s.md#submilli) — A runtime for executing agent-authored code with explicit controls over tool and resource access.
- [theloop](../projects/t.md#theloop) — An HTTP service that accepts agent requests and runs model-driven tool loops without storing session state on the server.
- [tool-once](../projects/t.md#tool-once) — tool-once wraps Python tools so repeated calls can reuse a previous result. Developers can limit duplicate calls and replay recorded results in tests.
- [TraderMarketCap](../projects/t.md#tradermarketcap) — An MCP server and API that give AI agents crypto market data where every number links to its source: prices, market caps, volume, top coins and market overview, with the exchanges and chain endpoints each figure came from. Agents call it directly over MCP.
- [Unified AI System](../projects/u.md#unified-ai-system) — A self-hosted AI gateway and control plane that exposes governed MCP tools, converts OpenAPI services to MCP, and proxies compatible model APIs with virtual-key budgets, caching, and audit.
- [Verified Action Protocol](../projects/v.md#verified-action-protocol) — An execution layer that journals planned agent actions, verifies side effects, and reconciles the recorded state before retrying.
- [Weave](../projects/w.md#weave) — A Rust tool-execution runtime that lets agents group independent tool calls into a short script and run them in parallel.
- [Zillapi](../projects/z.md#zillapi) — MIT-0 agent skills for querying Zillow property data through Zillapi’s hosted API; the repository contains client skills, while the MCP server is hosted.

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
