# Scripts

These Go commands maintain the Awesome AI Agents data and README. Run them from any working directory; each command locates the repository relative to its source file.

## Validate project data

`awesome-agents.json` is the single canonical project dataset. Validate project names, descriptions, categories, and source URLs before submitting a change. For a one-project contribution, pass the exact project name so live forge requests stay scoped to that project.

```shell
go run ./cmd/validate-data --project "Project name"
```

## Verify open-source eligibility

Checks the named project's direct repository against GitHub, GitLab.com, or Codeberg metadata. A successful public repository check is required; no particular license is required.

```shell
go run ./cmd/verify-forge-repositories --project "Project name"
```

The command updates only the named project's verification metadata. It fails on API errors or when that project has no qualifying public repository. `go run ./cmd/validate-data --project "Project name"` checks local catalog structure and live metadata for the named project. Do not run full-catalog live checks for a one-project change.

## Update GitHub stars

Fetches current repository stars and archived status for GitHub sources, updates `awesome-agents.json`, and appends or refreshes the UTC daily record in `github-stars-history.json`. `GITHUB_TOKEN` is optional and may be set to increase API limits.

```shell
GITHUB_TOKEN="your_github_pat" go run ./cmd/update-github-stars
```

Each result is saved as it is checked. Retry incomplete repositories on the
same UTC day with `go run ./cmd/update-github-stars --retry-missing`.

Run `go run ./cmd/update-github-stars --check` independently to check today's
saved history and repository metadata. The check lists missing repositories
and exits nonzero if incomplete. It also lists archived and not-found
repositories for review. Retries preserve completed checks, including 404s.

After today's snapshot succeeds, both the normal update and `--retry-missing`
recover gaps in the preceding 30 days between a repository's first active
snapshot and today, including days that have cumulative snapshots. The updater requests six weeks of
[GitHub star history](https://docs.github.com/en/rest/activity/starring#get-repository-star-history)
once per repository with missing days. It saves the daily counts in
`github-stars-history.json` under `github_stars_created[date][repository]`.
GitHub counts stars created, and its calendar days can differ from UTC.
Only recorded cumulative totals in `snapshots` determine net growth.

If GitHub omits a day or a request fails, rerun `--retry-missing` to resume.
`--check` reports outstanding activity gaps separately from today's snapshot
and makes no network requests.

The separate `github-star-activity.json` archive contains daily star activity
from January 15, 2024 or the repository's creation date through the archive's
recorded end date. Its arrays contain one count per calendar day from each
repository's `start`. The archive records GitHub repository IDs and creation
times. To rebuild it, use a persistent directory for resumable results:

```shell
python3 scripts/backfill-github-star-activity.py --work-dir /path/to/checkpoints
```

The command uses `GITHUB_TOKEN` or `gh auth token`, saves each completed
repository in the checkpoint directory, and writes the archive only when all
repositories succeed. Re-run it with the same directory to retry failures.
The generator combines the archive with newer daily activity and only ranks
projects with complete data for the requested period.

## Generate README

Uses `awesome-agents.json`, `awesome-categories.yaml`, `github-stars-history.json`, and `README.template.md` to generate `README.md`, including top starred and seven-day rising projects.

```shell
go run ./cmd/generate-readme
```

## Per-project workflow

For one new project, run:

```shell
go run ./cmd/verify-forge-repositories --project "Project name"
go run ./cmd/validate-data --project "Project name"
go run ./cmd/generate-readme
```

The two forge commands also support `--all` for an explicit full-catalog audit. They require either `--project "Project name"` or `--all`; no-argument calls fail instead of unexpectedly checking the full catalog. Run the GitHub star updater separately when refreshing catalog-wide metrics.
