# Maintainer triage

Use the disclosure command during review of items returned by `go run ./cmd/triage fetch`. Contributors answer the disclosure question in GitHub.

```sh
go run ./cmd/triage disclosure pr-body "$submitter_login" < pr-body.md
go run ./cmd/triage disclosure text "$comment_author_login" < comment.md
go run ./cmd/triage disclosure scan "$base..$head" "$review_repo" "$commit_author_login" "$commit_committer_login"
```

- Use `pr-body` for PR descriptions. Use `text` for issue bodies, comments, and PR reviews. Read the issue form's explicit disclosure answer directly. Before accepting a submission, ask the contributor to clarify any missing, conflicting, or incomplete disclosure.
- Use `scan` against a local review repository that already contains the required commit metadata. Supply the PR's commit range or the submitted project's relevant default-branch range. Use read-only forge views for candidate evidence and avoid acquiring candidate binaries or using submitted code. Report commit scanning as unverified if the required local metadata is unavailable.
- Pass forge-provided submitter, author, or committer logins that correspond to the evidence being reviewed. Matching logins and CHAOSS findings are review signals. Record them with the source link and confidence when available. Review the underlying evidence before deciding whether a commit counts toward recent maintenance.
- The command builds the pinned CHAOSS Disclosure revision in a temporary directory. The text modes load `disclosure-tools.json` from the project root. The JSON output contains the CHAOSS report and matching logins. A finding is a successful scan. A scanner error means the evidence is unverified.
