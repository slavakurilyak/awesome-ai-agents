# Repository traffic

[Audience report](../SPONSORS.md) · [Raw snapshots](history/) · [Daily workflow](../.github/workflows/github-traffic.yml)

At 06:37 UTC the Go collector requests daily views and clones plus the most popular paths and referrers from [GitHub’s traffic API](https://docs.github.com/en/rest/metrics/traffic). It saves all four responses together in one dated JSON file and keeps the first successful capture of the day. The report uses the latest observation per completed UTC date. Missing dates stay missing. Rankings and unique counts describe overlapping windows.

Run `go run ./cmd/update-github-traffic -offline` at the repository root to rebuild the report from saved data. Run without the flag to collect using a signed-in GitHub CLI account with traffic access. Review new snapshots before committing local changes.

For scheduled runs set the Actions secret `TRAFFIC_TOKEN` to a fine-grained token limited to this repository with read-only Administration and required Metadata. The workflow uses its built-in repository token to publish. Do not commit credentials. Retry missed runs from the Actions tab.
