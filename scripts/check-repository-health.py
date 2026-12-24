"""Read-only catalog audit. Emits one JSON log record per exception."""

import json
import os
import subprocess
import sys
import time
from collections import defaultdict
from functools import cache
from pathlib import Path
from urllib.parse import quote, unquote, urlencode, urlsplit

ROOT = Path(__file__).resolve().parents[1]
GITHUB = "github.com"
GITLAB = "gitlab.com"
CODEBERG = "codeberg.org"


def parse_source(url):
    parsed = urlsplit(url)
    host = (parsed.hostname or "").removeprefix("www.")
    if host not in (GITHUB, GITLAB, CODEBERG):
        return None
    parts = parsed.path.strip("/").split("/")
    if len(parts) < 2:
        return None  # Organization or user profile.
    end = 2
    if host == GITLAB:
        end = next((i for i in range(2, len(parts))
                    if parts[i] in ("-", "tree", "blob")), len(parts))
    repo = "/".join(parts[:end]).removesuffix(".git").lower()
    rest = parts[end:]
    if host == GITLAB and rest[:1] == ["-"]:
        rest = rest[1:]
    if host == CODEBERG and rest[:1] == ["src"] and rest[1:2] in (["branch"], ["tag"], ["commit"]):
        rest = ["src", *rest[2:]]
    if rest[:1] not in (["tree"], ["blob"], ["src"]):
        rest = []
    return host, repo, tuple(rest)


def request(command):
    for attempt in range(4):
        try:
            result = subprocess.run(command, capture_output=True, text=True, timeout=90)
        except subprocess.TimeoutExpired:
            if attempt == 3:
                raise RuntimeError("Forge request timed out") from None
            time.sleep(2**attempt)
            continue
        if result.returncode == 0:
            return json.loads(result.stdout)
        if command[0] == "gh" and result.stdout:
            response = json.loads(result.stdout)
            errors = response.get("errors", [])
            if response.get("data") and errors and all(e.get("type") == "NOT_FOUND" for e in errors):
                return response
        if command[0] == "curl" and "error: 404" in result.stderr:
            return None
        if attempt == 3:
            raise RuntimeError(result.stderr[:250])
        time.sleep(60 * 2**attempt if "rate limit" in result.stderr.lower() else 2**attempt)


def graphql(fields):
    return request(["gh", "api", "--hostname", GITHUB, "graphql", "-f",
                    "query={" + " ".join(fields) + "}"])


def repository_query(repo, fields):
    owner, name = repo.split("/", 1)
    return f'repository(owner:{json.dumps(owner)},name:{json.dumps(name)}){{{fields}}}'


def github_batch(keys):
    fields = "databaseId nameWithOwner isArchived visibility owner{login url}"
    aliases = [f"r{i}:" + repository_query(repo, fields) for i, repo in enumerate(keys)]
    response = graphql(aliases)
    for i, repo in enumerate(keys):
        yield repo, response["data"].get(f"r{i}")


@cache
def forge_api(host, repo, suffix=""):
    if host == GITLAB:
        base = "https://gitlab.com/api/v4/projects/" + quote(repo, safe="")
    elif host == CODEBERG:
        base = "https://codeberg.org/api/v1/repos/" + quote(repo)
    else:
        raise ValueError("Unexpected forge")
    return request(["curl", "--silent", "--show-error", "--fail", "--max-time", "45",
                    base + suffix])


def other_metadata(host, repo):
    data = forge_api(host, repo)
    if data is None:
        return None
    if host == GITLAB:
        owner = data["namespace"]
        return dict(nameWithOwner=data["path_with_namespace"],
                    owner=dict(login=owner["full_path"], url=owner["web_url"]),
                    visibility=data["visibility"].upper(), isArchived=data.get("archived", False))
    return dict(nameWithOwner=data["full_name"], owner=dict(login=data["owner"]["login"],
                url=data["owner"]["html_url"]), visibility="PRIVATE" if data["private"] else "PUBLIC",
                isArchived=data["archived"])


def path_type(host, repo, ref, path):
    if host == GITHUB:
        # Ask only for object types, never file contents.
        fields = (f'commit:object(expression:{json.dumps(ref)}){{__typename}} '
                  f'item:object(expression:{json.dumps(ref + ":" + path)}){{__typename}}')
        result = graphql([repository_query(repo, fields)])["data"]["repository"]
        if not result["commit"]:
            return None
        return result["item"]["__typename"] if result["item"] else "missing"

    encoded = quote(ref, safe="")
    prefix = "/repository" if host == GITLAB else ""
    if not forge_api(host, repo, prefix + "/commits/" + encoded):
        return None
    parent, _, name = path.rpartition("/")
    if host == CODEBERG:
        entries = forge_api(host, repo, "/contents/" + quote(parent) + "?ref=" + encoded)
        for entry in entries or []:
            if entry["name"] == name:
                return "Tree" if entry["type"] == "dir" else "Blob"
    else:
        for page in range(1, 101):
            query = urlencode(dict(ref=ref, path=parent, page=page, per_page=100))
            entries = forge_api(host, repo, "/repository/tree?" + query)
            for entry in entries or []:
                if entry["name"] == name:
                    return "Tree" if entry["type"] == "tree" else "Blob"
            if not entries or len(entries) < 100:
                break
        else:
            raise RuntimeError("Incomplete GitLab tree")
    return "missing"


def check_path(host, repo, rest):
    kind, *parts = rest
    expected = {"tree": "Tree", "blob": "Blob"}.get(kind)
    # Try longest ref first, including refs with embedded slashes.
    for index in range(len(parts) - 1, 0, -1):
        ref = unquote("/".join(parts[:index]))
        path = unquote("/".join(parts[index:]))
        actual = path_type(host, repo, ref, path)
        if actual is not None:
            if actual == "missing" or (expected and actual != expected):
                return "missing or wrong path type"
            return None
    return "invalid or unresolved ref"


def findings(repo, metadata, sources, history):
    if not metadata:
        yield "repository unavailable"
        return
    if metadata["visibility"] != "PUBLIC" or metadata["isArchived"]:
        yield "private or archived repository"
    if metadata["nameWithOwner"].lower() != repo:
        yield "canonical URL changed"
    if history is not None:
        expected = history.get(repo, {}).get("repository_id")
        if not expected or expected != metadata["databaseId"]:
            yield "repository ID missing or changed"
    owner = metadata["owner"]
    for source in sources:
        if source.get("repository_status") in ("not_found", "archived", "check_failed"):
            yield "catalog status: " + source["repository_status"]
        if source["source"] in ("github", "gitlab", "codeberg") and (
                source.get("repository_owner") != owner["login"] or
                source.get("repository_owner_url") != owner["url"]):
            yield "owner mismatch"


def main():
    data = json.loads((ROOT / "awesome-agents.json").read_text())
    history = json.loads((ROOT / "github-star-activity.json").read_text())["repositories"]
    repos = defaultdict(list)
    paths = defaultdict(list)
    issues = []

    def flag(reason, entries, **details):
        record = dict(reason=reason, sources=[(pid, s["source_url"]) for pid, s in entries],
                      **details)
        issues.append(record)
        print("HEALTH_FLAG " + json.dumps(record), flush=True)

    print("Auditing commit", subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip())
    for project in data["agents"]:
        for source in project["sources"]:
            entry = (project["id"], source)
            parsed = parse_source(source["source_url"])
            if not parsed:
                if source["source"] in ("github", "gitlab", "codeberg"):
                    flag("invalid repository URL", [entry])
                continue
            host, repo, rest = parsed
            repos[host, repo].append(entry)
            if rest:
                paths[parsed].append(entry)

    live = {}
    github = [repo for host, repo in repos if host == GITHUB]
    for start in range(0, len(github), 40):
        keys = github[start:start + 40]
        for repo, metadata in github_batch(keys):
            live[GITHUB, repo] = metadata
    identities = {}
    for (host, repo), entries in repos.items():
        if host != GITHUB:
            live[host, repo] = other_metadata(host, repo)
        meta = live[host, repo]
        baseline = history if host == GITHUB else None
        if host == GITHUB and meta:
            previous = identities.setdefault(meta["databaseId"], repo)
            if previous != repo:
                flag("multiple repository keys for one ID", entries + repos[host, previous])
        reasons = findings(repo, meta, [s for _, s in entries], baseline)
        for reason in sorted(set(reasons)):
            flag(reason, entries, live=meta, expected_id=(baseline or {}).get(repo, {}).get("repository_id"))

    for (host, repo, rest), entries in paths.items():
        parent = live[host, repo]
        if parent:
            reason = check_path(host, parent["nameWithOwner"], rest)
            if reason:
                flag(reason, entries)
    if not github:
        raise RuntimeError("No GitHub repositories scanned")
    summary = (f"Repository health: {len(repos)} repositories ({len(github)} GitHub), "
               f"{len(paths)} linked paths, {len(issues)} flags")
    print(summary)
    if os.getenv("GITHUB_STEP_SUMMARY"):
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as output:
            print(summary, file=output)
    return int(bool(issues))


if __name__ == "__main__":
    sys.exit(main())
