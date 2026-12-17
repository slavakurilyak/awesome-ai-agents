import argparse
import concurrent.futures
import datetime
import json
import os
import pathlib
import re
import subprocess
import sys
import time
import urllib.error
import urllib.request

parser = argparse.ArgumentParser(
    description="Recover historical GitHub stars created for catalog repositories"
)
parser.add_argument(
    "--work-dir", required=True, help="directory for resumable per-repository results"
)
parser.add_argument(
    "--output", default="github-star-activity.json", help="completed archive output"
)
args = parser.parse_args()
root = pathlib.Path(__file__).resolve().parent.parent
out = pathlib.Path(args.work_dir).resolve()
out.mkdir(parents=True, exist_ok=True)
cutoff = datetime.date(2024, 1, 15)
today = datetime.datetime.now(datetime.timezone.utc).date()
token = (
    os.environ.get("GITHUB_TOKEN")
    or subprocess.check_output(["gh", "auth", "token"], text=True).strip()
)
data = json.loads((root / "awesome-agents.json").read_text())
repos = sorted(
    {
        re.match(
            r"https?://(?:www\.)?github\.com/([^/]+/[^/?#]+)", s["source_url"], re.I
        )
        .group(1)
        .removesuffix(".git")
        .lower()
        for p in data["agents"]
        for s in p["sources"]
        if s["source"] == "github"
    }
)


def request(path):
    for attempt in range(4):
        req = urllib.request.Request(
            "https://api.github.com/" + path,
            headers={
                "Authorization": "Bearer " + token,
                "Accept": "application/vnd.github+json",
                "X-GitHub-Api-Version": "2022-11-28",
                "User-Agent": "awesome-ai-agents-history",
            },
        )
        try:
            with urllib.request.urlopen(req, timeout=30) as resp:
                return json.load(resp)
        except (urllib.error.HTTPError, urllib.error.URLError, TimeoutError) as err:
            if isinstance(err, urllib.error.HTTPError) and err.code not in (
                403,
                429,
                500,
                502,
                503,
                504,
            ):
                raise
            if attempt == 3:
                raise
            time.sleep(2**attempt)


def collect(repo):
    file = out / (repo.replace("/", "__") + ".json")
    if file.exists():
        existing = json.loads(file.read_text())
        existing_start = datetime.date.fromisoformat(existing["start"])
        if (
            existing.get("repository") == repo
            and existing_start >= cutoff
            and existing.get("end") == (today - datetime.timedelta(days=1)).isoformat()
            and len(existing["days"]) == max(0, (today - existing_start).days)
            and all(type(value) is int and value >= 0 for value in existing["days"])
        ):
            return "existing", repo
    metadata = request("repos/" + repo)
    created = datetime.date.fromisoformat(metadata["created_at"][:10])
    start = max(cutoff, created)
    counts = {}
    for page in range(1, 101):
        weeks = request(
            "repos/" + repo + "/stargazers/history?per_page=30&page=" + str(page)
        )
        if not isinstance(weeks, list):
            raise ValueError("invalid response")
        oldest = None
        for week in weeks:
            day = datetime.datetime.fromtimestamp(
                week["week"], datetime.timezone.utc
            ).date()
            if day.weekday() == 5:
                day += datetime.timedelta(days=1)
            if (
                day.weekday() != 6
                or len(week["days"]) != 7
                or any(type(n) is not int or n < 0 for n in week["days"])
                or sum(week["days"]) != week["total"]
            ):
                raise ValueError("invalid weekly record")
            oldest = day if oldest is None else min(day, oldest)
            for index, value in enumerate(week["days"]):
                d = day + datetime.timedelta(days=index)
                if start <= d < today:
                    key = d.isoformat()
                    if key in counts:
                        raise ValueError("overlapping weeks")
                    counts[key] = value
        if not weeks or oldest <= start:
            break
    else:
        raise ValueError("pagination limit reached")
    expected = (today - start).days
    if len(counts) != max(0, expected):
        raise ValueError(
            f"incomplete history from {start}: {len(counts)} of {expected} days"
        )
    result = {
        "repository": repo,
        "repository_id": metadata["id"],
        "canonical_repository": metadata["full_name"],
        "created_at": metadata["created_at"],
        "start": start.isoformat(),
        "end": (today - datetime.timedelta(days=1)).isoformat(),
        "days": [
            counts[(start + datetime.timedelta(days=i)).isoformat()]
            for i in range(max(0, expected))
        ],
    }
    tmp = file.with_suffix(".tmp")
    tmp.write_text(json.dumps(result, separators=(",", ":")) + "\n")
    os.replace(tmp, file)
    return "saved", repo


failures = []
with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
    jobs = {pool.submit(collect, repo): repo for repo in repos}
    for number, job in enumerate(concurrent.futures.as_completed(jobs), 1):
        try:
            status, repo = job.result()
            if number % 25 == 0:
                print(number, "/", len(repos), status, repo, flush=True)
        except Exception as err:
            repo = jobs[job]
            failures.append((repo, str(err)))
            print("FAIL", repo, str(err), flush=True)
print("COMPLETE", len(repos) - len(failures), "FAILED", len(failures), flush=True)
(out / "failures.json").write_text(json.dumps(failures, indent=2) + "\n")
if not failures:
    results = [
        json.loads((out / (repo.replace("/", "__") + ".json")).read_text())
        for repo in repos
    ]
    archive = {
        "source": "https://docs.github.com/en/rest/activity/starring#get-repository-star-history",
        "through": (today - datetime.timedelta(days=1)).isoformat(),
        "repositories": {item.pop("repository"): item for item in results},
    }
    target = pathlib.Path(args.output)
    if not target.is_absolute():
        target = root / target
    temporary = target.with_suffix(".tmp")
    with temporary.open("w") as stream:
        stream.write("{\n")
        stream.write('  "source": ' + json.dumps(archive["source"]) + ",\n")
        stream.write('  "through": ' + json.dumps(archive["through"]) + ",\n")
        stream.write('  "repositories": {\n')
        for index, (repo, record) in enumerate(archive["repositories"].items()):
            separator = "," if index < len(repos) - 1 else ""
            stream.write(
                "    "
                + json.dumps(repo)
                + ": "
                + json.dumps(record, separators=(",", ":"))
                + separator
                + "\n"
            )
        stream.write("  }\n}\n")
    os.replace(temporary, target)
sys.exit(bool(failures))
