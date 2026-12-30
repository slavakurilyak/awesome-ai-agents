# Maintainer triage

Use the disclosure command during review of items returned by `go run ./cmd/triage fetch`. Contributors answer the disclosure question in GitHub.

```sh
go run ./cmd/triage disclosure issue-body "$submitter_login" < issue-body.md
go run ./cmd/triage disclosure pr-body "$submitter_login" < pr-body.md
go run ./cmd/triage disclosure text "$comment_author_login" < comment.md
go run ./cmd/triage disclosure scan "$base..$head" "$review_repo" "$commit_author_login" "$commit_committer_login"
```

- Use `issue-body` for issues and `pr-body` for PR descriptions. Both include the explicit answer in `ai_disclosure`. Use `text` for comments and reviews. Review ambiguous answers against the original body. The command records observations and never posts replies.
- Use `scan` against a local review repository that already contains the required commit metadata. Supply the PR's commit range or the submitted project's relevant default-branch range. Use read-only forge views for candidate evidence and avoid acquiring candidate binaries or using submitted code. Report commit scanning as unverified if the required local metadata is unavailable.
- Pass forge-provided submitter, author, or committer logins that correspond to the evidence being reviewed. Treat a supplied login ending in `-dot` as an OpenAI Dot contribution unless that author or contributor states otherwise. The wrapper reports this as an assumption based on the login. Check the author’s statements in the submission and discussion, and pass `--dot-author-disputes=LOGIN` alongside the same login if they state otherwise. Report their statement and its source. Record matching logins, explicit disclosures, and CHAOSS findings with the source link and confidence when available. Review the underlying evidence before deciding whether a commit counts toward recent maintenance.
- The command builds the pinned CHAOSS Disclosure revision in a temporary directory. The text modes load `disclosure-tools.json` from the project root. The JSON output includes the CHAOSS report, matching logins, `dot_login_assumptions` with either `assumed_openai_dot` or `author_disputes`, and separate arrays for OpenAI Dot, Muse Code, and Hermes Agent disclosures. The option applies to the named login in all modes. The wrapper does not fetch discussion or interpret contrary statements automatically. A scanner error means the evidence is unverified.
- `disclosure-tools.json` supplements the CHAOSS built-in tool and model names with custom names missing from the built-in list, including the OpenAI Dot, Muse Code, and Hermes Agent names handled by this wrapper and other agent names appearing in disclosures reviewed for this repository. The CHAOSS statement detector requires a named tool on a line with disclosure wording, so a generic statement such as "drafted with AI assistance" scores zero in the deterministic scan. Read the original answer, including freeform text, before classifying a disclosure.

## Disclosure policy

Follow the [contribution guide](../../CONTRIBUTING.md#ai-disclosure). New submissions require an answer. For issues and PRs opened before December 31, 2026 (UTC), corrections and additions are voluntary, including on open items. Do not request retrospective edits or block review over missing information. Use `created_at` in the fetch output to identify the original opening date even when a submission was edited later.

| `ai_disclosure.status` | Meaning |
| --- | --- |
| `complete` | The contributor declared no AI use, or reported AI use with a tool and model for each pair. |
| `missing` | No disclosure answer was found. AI use is unknown. |
| `incomplete` | The contributor reported AI use but a tool or matching model is missing. |
| `needs_review` | The evidence is ambiguous, conflicting, or unavailable for verification. |

The optional `reason` explains a classification for maintainers. It does not create a request for the contributor. Only an explicit negative answer sets `ai_used` to `false`.

## Contribution graph data

`go run ./cmd/triage fetch` records observations in the repository-root [`submission-disclosures.json`](../../submission-disclosures.json). Each key is the lowercase repository name followed by `#` and the GitHub submission number. The record includes the kind, GitHub author and account ID, submission URL, last update time, and explicit assessment. An issue and a pull request have independent records even when one accepts the other. The ledger can be versioned to carry observations across checkouts.

Build tool and model edges from records where `ai_disclosure.status` is `complete` and `ai_disclosure.ai_used` is true. Each `tools[]` entry stores the harness in `tool`, the reported model in `model`, and any description in `use`. Triage accepts separate issue form fields, labeled `Harness:` and `Model:` lines, older `Tool | Model` rows, and clear freeform disclosures. Keep `model not shown` as an unavailable model value. Complete no-AI answers have `ai_used: false`. All other statuses yield no attribution edges. CHAOSS findings and account signals are independent of this ledger.

A fetch with no cursor starts with the open backlog. Incremental fetches also record issues and PRs that GitHub reports as updated since the saved cursor, including submissions closed between polls. The `open_items` output still contains only newly opened or changed open items for review. The ledger stores the latest observed declaration for each submission. If a contributor removes or changes details, the next observation replaces the previous declaration even when the new one is incomplete. Earlier closed history and intermediate edits between polls are outside the ledger's coverage. Voluntary edits to the issue or PR body are picked up on the next fetch.

## Scanner evidence

These PR statements and Git co-author trailers show what was disclosed. Establishing account identity requires independent evidence.

| Agent | PR statement | Co-author trailer value |
| --- | --- | --- |
| OpenAI Dot | This PR was generated by OpenAI Dot. | `ChatGPT dot <noreply@openai.com>` |
| Muse Code | Generated with Muse Code powered by Meta Muse Spark | `Muse Code <muse-code@meta.com>` or `Muse Code <muse-code@users.noreply.github.com>` |
| Hermes Agent | Contains content generated by Hermes Agent (glm-5.3). | `Hermes Agent <hermes@nousresearch.com>` |
