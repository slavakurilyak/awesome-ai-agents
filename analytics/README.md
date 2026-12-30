# Repository traffic

[Audience report](../SPONSORS.md) · [Raw snapshots](history/) · [Daily workflow](../.github/workflows/github-traffic.yml)

At 06:37 UTC the Go collector requests daily views and clones plus the most popular paths and referrers from [GitHub’s traffic API](https://docs.github.com/en/rest/metrics/traffic). It saves all four responses together in one dated JSON file and keeps the first successful capture of the day. The report uses the latest observation per completed UTC date. Missing dates stay missing. Rankings and unique counts describe overlapping windows.

Run `go run ./cmd/update-github-traffic -offline` at the repository root to rebuild the report from saved data. Run without the flag to collect using a signed-in GitHub CLI account with traffic access. Review new snapshots before committing local changes.

For scheduled runs set the Actions secret `TRAFFIC_TOKEN` to a fine-grained token limited to this repository with read-only Administration and required Metadata. The workflow uses its built-in repository token to publish. Do not commit credentials. Retry missed runs from the Actions tab.

## Developer activity

[Developer activity and AI adoption](ACTIVITY.md) · [Monthly and aggregate JSON](activity.json) · [Submission guide](../CONTRIBUTING.md)

The daily workflow reads all available public issues and pull requests in creation order and checks totals against a separate GraphQL query. It rebuilds the report from GitHub each day. Edits, deletions and reopened issues can revise earlier months. The 30-day window includes the current partial UTC day and the preceding 29 dates.

- Openings count on creation. Closed issues use GitHub’s current closure timestamp. Merges use the PR merge timestamp. Median time to merge measures creation to merge for PRs merged in that period. It includes maintainer merges and automation.
- Distinct authors count GitHub user IDs opening issues or PRs. Bot accounts and missing identities are excluded from author counts. First-time authors first appeared within the window. Returning authors first appeared earlier. Repeat authors opened multiple items within the window. Comments, reviews and pushes alone do not count.
- Accepted projects count [credited projects](../contributions.json) on their earliest recorded acceptance PR merge or direct commit date. One PR can accept many projects. Issue credits count distinct source issues linked to those acceptances. A closed issue alone does not establish acceptance.
- Disclosure coverage uses all issues and PRs opened in the period, including maintenance work and submissions predating the form. The existing triage parser reads the latest public body. An issue and its accepting PR are separate submissions. The report separates missing answers, incomplete tool or model details, and answers needing review. Only an explicit no counts as no AI use. Retrospective updates are optional under the [contribution guide](../CONTRIBUTING.md#ai-disclosure).
- Rankings count submissions with complete AI disclosures. [Label normalization](../cmd/triage/activity_tools.go) groups known interface variants, model IDs and effort settings. Unrecognized or combined labels go into Other. The monthly JSON includes harness, family, model and pair counts. These self-reports do not measure market share or API consumption.
- Only aggregate results are published here. The incremental triage ledger and cursor are independent of this full refresh.

To reproduce with an authenticated GitHub CLI, run these commands from the repository root. The activity command also checks GitHub totals and resolves direct commit dates. It leaves the triage cursor and disclosure ledger untouched.

```sh
gh api --paginate --slurp 'repos/slavakurilyak/awesome-ai-agents/issues?state=all&sort=created&direction=asc&per_page=100' | go run ./cmd/triage activity
go run ./cmd/update-github-traffic -offline
```
