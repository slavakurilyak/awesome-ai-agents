## Contribution checklist

- [ ] I reviewed the [contribution guide](https://github.com/slavakurilyak/awesome-ai-agents/blob/main/CONTRIBUTING.md).
- [ ] For each new project, I assigned its stable ID and ran `go run ./cmd/verify-forge-repositories --project "Project name"`, `go run ./cmd/validate-data --project "Project name"`, `go run ./cmd/contributions validate --project "Project name"`, `go run ./cmd/contributions validate`, and `go run ./cmd/generate-readme`. The maintainer records and verifies the submitter from GitHub PR metadata before merge.
- [ ] Every third-party project added has a direct public repository on GitHub, GitLab.com, or Codeberg; no particular license is required.
- [ ] Every third-party project added has at least one substantive, non-automated commit to its default branch within the six months before review.
- [ ] I used the optional [Awesome AI Agents Curation skill](https://github.com/slavakurilyak/awesome-ai-agents/tree/main/skills/awesome-ai-agents-curation) to prepare or review this contribution.
- [ ] If this PR changes files under `skills/`, those changes are intentional and described below.

Using the skill is encouraged but not required. Contributions that follow `CONTRIBUTING.md` are welcome either way.

## Summary

Describe the change and link any related issue.

## AI disclosure (required)

We ask for AI disclosure so the community can understand how submissions were prepared. Projects are evaluated by the same criteria regardless of whether AI helped prepare the submission.

<!--
Select exactly one option. If AI was used, copy the two lines below outside this comment.
Repeat both lines for each combination you used. If the harness did not display a model,
enter "model not shown". You may add a Use line describing its role.

Harness: <app or CLI>
Model: <model name or ID>
-->

- [ ] AI was used
- [ ] AI was not used

<!-- If you used AI, add your tool and model lines here. -->

## Evidence

For project submissions, link the project's direct public repository on GitHub, GitLab.com, or Codeberg, plus evidence supporting the entry and how readers can try or inspect it. Maintainers verify only the submitted project's forge metadata and recent default-branch commit activity; profile updates, stars, and bot-only dependency or metadata changes do not count as project maintenance. Full-catalog live checks are separate audits, not a per-PR requirement.

## Skill changes (if applicable)

If this PR intentionally changes the public skill, explain why and summarize the change. Leave this section blank otherwise.

## Contribution credit (required for project submissions)

- Original submission issue or pull request (if different from this PR; link the source):
- Submitted by: automatic from this PR's GitHub author for a direct addition; otherwise link the original submission:
- Founder or team member (self-reported): yes / no / not stated
- Current maintainer(s), if known:
- Public evidence identifying current maintainer(s), if available:

Every new project needs a `submitted_by` record before merge. For direct additions, the maintainer runs `go run ./cmd/contributions record-direct-pr --project "Project name" --pr <pull-request-number>` to copy the author and numeric account ID from GitHub PR metadata; contributors do not need to enter those values. For an issue or earlier-PR submission, credit that original author instead. Do not infer submitter from a follow-up catalog-edit PR's author or maintainer from repository ownership. Founder/team claims without independent evidence are labeled self-reported; maintainer claims without independent evidence are labeled self-reported too.
