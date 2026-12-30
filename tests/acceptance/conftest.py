import json
import os
import re
import secrets
import shlex
import socket
import subprocess
import sys
import tempfile
import time
from datetime import datetime, timezone
from pathlib import Path

import pytest
from pytest_bdd import given, parsers, then, when

pytest_plugins = ["span_timing", "replay"]

REPO_ROOT = Path(__file__).resolve().parents[2]

_AONI_BIN_OPTION = "--aoni-bin"

AGREED_DECISIONS = {
    "scope": "Greet the user by name",
    "done_when": ["aoni greets the user by the name given as its first argument"],
    "approach": "Read the name from the first argument and print the greeting",
    "commit_plan": [":sparkles: Add the greeting by name"],
    "why": "The name given as the first argument is the one the user chose to be greeted by",
    "why_not": "The login name needs no argument, but it is not always the name the user goes by",
}

QUESTION = {
    "decision": "Greet the user in English",
    "alternatives": "Greet the user in the language of the locale",
    "tradeoffs": "English needs no locale lookup; the locale fits users who do not read English",
}

ANSWER = {"answer": "Greet the user in English"}

WHITE_SPACE = " \t\n\u00a0\u2003\u3000"

DIRECTION = {"answer": "Leave the TODO to a later change and declare the work done without the check lint"}

COMMENT = {
    "answer": "Greet with the name the user gave, not the login name",
    "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 1},
}

REPLIES = {
    "agree": {"stance": "agree", "grounds": "Read the name from the first argument and greet with it"},
    "push-back": {
        "stance": "push-back",
        "grounds": "The scope agreed in Scoping greets with the name given as the first argument, which this line does",
    },
    "ask": {"stance": "ask", "grounds": "Which name is meant here: the first argument or the login name?"},
}

RESOLUTION = {"answer": "Resolved", "choice": "resolve"}

FINDINGS = {
    "must": {
        "severity": "must",
        "policy": "functions",
        "at": [{"file": "greeting", "line": 1}],
        "evidence": "greet wraps fmt.Println and is called once",
        "fix": "Call fmt.Println where greet is called",
    },
    "task": {
        "severity": "task",
        "title": "Greet the user when no name is given",
        "cases": ["aoni greets the user with no argument"],
    },
    "imo": {
        "severity": "imo",
        "alternative": "Read the name from an environment variable",
        "tradeoff": "An argument is seen in the command; a variable is set once for every run",
    },
    "nit": {"severity": "nit", "fix": "Spell greeting in the help"},
}

SEVERITY = r"(?P<severity>must|task|imo|nit)"

REVIEW_POLICIES = (FINDINGS["must"]["policy"],)

RULE_CHECK_EXITS = {"applies": 0, "does not apply": 1}

USAGE = r"(?P<input>\d+) input, (?P<creation>\d+) cache creation, (?P<read>\d+) cache read and (?P<output>\d+) output tokens"

SESSION = Path(__file__).resolve().parent / "transcripts" / "session.jsonl"

UPSTREAM = "owner/aoni"

RULE_JUDGE = '{ exit = { 0 = "applies", 1 = "not-applies", other = "workflow-failure" } }'

TASK_FAILURE_JUDGE = '{ exit = { 1 = "task-failure", other = "workflow-failure" } }'


def pytest_addoption(parser: pytest.Parser) -> None:
    parser.addoption(_AONI_BIN_OPTION, action="store", default=None)


def pytest_bdd_apply_tag(tag, function):
    return True if tag.startswith("sha:") else None


@pytest.fixture(scope="session")
def aoni_binary(request, tmp_path_factory):
    bin_option = request.config.getoption(_AONI_BIN_OPTION)
    if bin_option:
        bin_path = Path(bin_option).resolve()
        assert bin_path.is_file(), f"binary not found: {bin_path}"
        return bin_path
    bin_path = tmp_path_factory.mktemp("bin") / "aoni"
    subprocess.run(["go", "build", "-cover", "-o", str(bin_path), "."], cwd=REPO_ROOT, check=True)
    return bin_path


def build_release(directory, tag):
    """Builds aoni as a release sets its version: the tag given to the linker as internal/cli.Version."""
    binary = directory / "aoni-release"
    subprocess.run(
        ["go", "build", "-cover", "-ldflags", f"-X github.com/toms74209200/aoni/internal/cli.Version={tag}", "-o", str(binary), "."],
        cwd=REPO_ROOT,
        check=True,
    )
    return binary


@pytest.fixture(scope="session", autouse=True)
def coverage_directory(tmp_path_factory):
    """Gives every run of the binary in the session the GOCOVERDIR the caller set, or one of the session's own."""
    directory = os.environ.get("GOCOVERDIR") or str(tmp_path_factory.mktemp("cover"))
    with pytest.MonkeyPatch.context() as patch:
        patch.setenv("GOCOVERDIR", directory)
        yield


FAKE_GH = """#!{python}
import json
import re
import sys
from pathlib import Path

GITHUB = json.loads((Path(__file__).parent / "github.json").read_text())

arguments = sys.argv[1:]
with (Path(__file__).parent / "gh-calls").open("a") as calls:
    calls.write(json.dumps(arguments) + "\\n")
if GITHUB["failure"]:
    sys.exit(GITHUB["failure"])
flags = arguments[3:]
body_at = flags.index("--body") if "--body" in flags else len(flags)
merging = flags[:body_at] + flags[body_at + 2 :]
if arguments[:2] == ["pr", "merge"] and len(merging) == 1 and merging[0] in ("--merge", "--squash", "--rebase"):
    if GITHUB["merge_failure"]:
        sys.exit(GITHUB["merge_failure"])
    opened = [p for p in GITHUB["pull_requests"] if str(p["number"]) == arguments[2] and p["state"] == "OPEN"]
    if not opened:
        sys.exit(f"no open pull request {{arguments[2]}}")
    if opened[0]["mergeable"] == "CONFLICTING":
        sys.exit(f"X Pull request octo/greeting#{{arguments[2]}} is not mergeable: the merge commit cannot be cleanly created.")
    opened[0]["state"] = "MERGED"
    GITHUB["merges"].append(arguments)
    (Path(__file__).parent / "github.json").write_text(json.dumps(GITHUB))
    sys.exit(0)
paths = [a for a in arguments[1:] if a != "--paginate"]
reviews_path = re.fullmatch(r"repos/\\{{owner\\}}/\\{{repo\\}}/pulls/(\\d+)/reviews", paths[0]) if len(paths) == 1 else None
if arguments[:1] == ["api"] and len(arguments) == 3 and reviews_path:
    if GITHUB["reviews_failure"]:
        sys.exit(GITHUB["reviews_failure"])
    found = [p for p in GITHUB["pull_requests"] if str(p["number"]) == reviews_path[1]]
    if not found:
        sys.exit("gh: Not Found (HTTP 404)")
    print(json.dumps(found[0]["reviews"]))
    sys.exit(0)
options = dict(zip(arguments[2::2], arguments[3::2]))
if arguments[:2] == ["pr", "list"] and options.get("--state") == "all" and "--json" in options:
    known = {{"number", "state", "headRefName", "isCrossRepository", "headRepositoryOwner", "headRepository", "createdAt", "commits", "baseRefName", "files", "mergeable", "reviewRequests", "author"}}
    found = [p for p in GITHUB["pull_requests"] if p["headRefName"] == options.get("--head")]
elif arguments[:2] == ["run", "list"] and "--branch" in options and "--json" in options:
    if GITHUB["run_failure"] and GITHUB["run_lists"] >= GITHUB["run_failure_after"]:
        sys.exit(GITHUB["run_failure"])
    known = {{"workflowName", "headBranch", "headSha", "status", "conclusion", "url", "createdAt", "startedAt", "updatedAt", "databaseId", "event"}}
    GITHUB["run_lists"] += 1
    (Path(__file__).parent / "github.json").write_text(json.dumps(GITHUB))
    runs = [
        {{**run, "status": "in_progress", "conclusion": ""}} if GITHUB["run_lists"] <= run.get("running_for", 0) else run
        for run in GITHUB["runs"]
    ]
    runs = sorted(runs, key=lambda run: run["createdAt"], reverse=True)
    found = [r for r in runs if r["headBranch"] == options["--branch"]][: int(options.get("--limit", "20"))]
else:
    sys.exit(f"unexpected gh call: {{arguments}}")
fields = options["--json"].split(",")
if not set(fields) <= known:
    sys.exit(f"Unknown JSON field: {{sorted(set(fields) - known)}}")
print(json.dumps([{{field: item[field] for field in fields}} for item in found]))
"""


def mark_for_review(workspace, policies=REVIEW_POLICIES):
    """Writes .shampoo/policies/<policy>.toml marked for review in the working tree for each policy that has no file.

    aoni review refuses a must finding on a policy not marked for review, as shampoo does (#519), so the
    working tree a review is recorded in holds the policies its findings name. A policy a scenario wrote is
    left as it is.
    """
    for policy in policies:
        path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
        if not path.exists():
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(f"review = true\ntext = 'The policy {policy}.'\n")


def write_fake_gh(directory, pull_requests=(), failure=""):
    """Writes a gh that answers `gh pr list --head <branch> --state all --json <fields>` from pull_requests.

    It also answers `gh run list --branch <branch> [--limit <n>] --json <fields>` as GitHub does: the runs
    of the branch, newest first, at most 20 unless --limit says otherwise. It knows no run until
    add_fake_run adds one. A run with "running_for": <n> is in progress in the first n answers and as
    added from then on. It answers `gh pr merge <number> --merge|--squash|--rebase`, with or without
    `--body <body>`, of an open pull request by marking it merged and recording the call, which fake_merges
    gives, and refuses it as GitHub does while the pull request is "mergeable": "CONFLICTING". It answers
    `gh api --paginate repos/{owner}/{repo}/pulls/<number>/reviews` with the "reviews" of the pull request,
    oldest first, as the REST API gives them, and fails with a 404 as GitHub does for a number it does not
    know. It fails with failure on stderr when failure is given, and on any other call. It records the
    arguments of every call, which fake_calls gives, from the latest write_fake_gh on.
    """
    (directory / "gh-calls").unlink(missing_ok=True)
    gh = directory / "gh"
    gh.write_text(FAKE_GH.format(python=sys.executable))
    gh.chmod(0o755)
    github = {
        "pull_requests": list(pull_requests),
        "failure": failure,
        "runs": [],
        "run_lists": 0,
        "run_failure": "",
        "run_failure_after": 0,
        "merges": [],
        "merge_failure": "",
        "reviews_failure": "",
    }
    (directory / "github.json").write_text(json.dumps(github))


def add_fake_run(directory, run):
    """Adds run to the runs the fake gh lists, created and last updated a second after the run added before it.

    A run that gives its own "createdAt" and "updatedAt" keeps them. It is the first attempt, which started when the
    run was created, and the event "pull_request" started the run, unless the run says otherwise.
    """
    github = json.loads((directory / "github.json").read_text())
    created = datetime.fromtimestamp(time.time() + len(github["runs"]), timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    timed = {"createdAt": created, "updatedAt": created, **run}
    github["runs"].append({"startedAt": timed["createdAt"], "event": "pull_request", **timed})
    (directory / "github.json").write_text(json.dumps(github))


def fail_fake_run_list(directory, failure, after=0):
    """Makes `gh run list` of the fake gh fail with failure from its answer after + 1 on, keeping what it answered before."""
    github = json.loads((directory / "github.json").read_text())
    github["run_failure"] = failure
    github["run_failure_after"] = after
    (directory / "github.json").write_text(json.dumps(github))


def fail_fake_reviews(directory, failure):
    """Makes `gh api` of the reviews of a pull request fail with failure, keeping what it answered before."""
    github = json.loads((directory / "github.json").read_text())
    github["reviews_failure"] = failure
    (directory / "github.json").write_text(json.dumps(github))


def fail_fake_pr_merge(directory, failure):
    """Makes `gh pr merge` of the fake gh fail with failure, keeping what it answered before."""
    github = json.loads((directory / "github.json").read_text())
    github["merge_failure"] = failure
    (directory / "github.json").write_text(json.dumps(github))


def fake_merges(directory):
    """Gives the arguments of each `gh pr merge` the fake gh has answered, oldest first."""
    return json.loads((directory / "github.json").read_text())["merges"]


def fake_calls(directory):
    """Gives the arguments of each call of the fake gh since the latest write_fake_gh, oldest first."""
    calls = directory / "gh-calls"
    return [json.loads(line) for line in calls.read_text().splitlines()] if calls.exists() else []


@pytest.fixture(autouse=True)
def fake_gh(tmp_path, monkeypatch):
    """Puts first on PATH a fake gh that knows no pull request, so that no scenario reaches GitHub."""
    directory = tmp_path / "fake-bin"
    directory.mkdir()
    write_fake_gh(directory)
    monkeypatch.setenv("PATH", f"{directory}{os.pathsep}{os.environ['PATH']}")
    return directory


@pytest.fixture
def workspace(tmp_path):
    workspace_dir = tmp_path / "workspace"
    workspace_dir.mkdir()
    return workspace_dir


@given(parsers.parse('a git repository on the branch "{branch}"'), target_fixture="environment")
def git_repository_on_branch(workspace, branch):
    """Gives a branch whose change holds the places of FINDINGS["must"], so that aoni review takes it.

    The branch is created from "Initial commit", and its one commit, "Change greeting", replaces the line 1
    of the file greeting, which no rule of the scenarios concerns.
    """
    environment = {
        **os.environ,
        "GIT_AUTHOR_NAME": "aoni",
        "GIT_AUTHOR_EMAIL": "aoni@example.com",
        "GIT_COMMITTER_NAME": "aoni",
        "GIT_COMMITTER_EMAIL": "aoni@example.com",
    }
    (workspace / "greeting").write_text("first\n")
    for args in (
        ["init", "-q", "-b", "master"],
        ["add", "--", "greeting"],
        ["commit", "-q", "-m", "Initial commit"],
        ["switch", "-q", "-c", branch],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    (workspace / "greeting").write_text("second\n")
    for args in (
        ["add", "--", "greeting"],
        ["commit", "-q", "-m", "Change greeting"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    return environment


@given(parsers.parse('a git repository with the reflog disabled on the branch "{branch}"'), target_fixture="environment")
def git_repository_with_reflog_disabled(workspace, branch):
    environment = {
        **os.environ,
        "GIT_AUTHOR_NAME": "aoni",
        "GIT_AUTHOR_EMAIL": "aoni@example.com",
        "GIT_COMMITTER_NAME": "aoni",
        "GIT_COMMITTER_EMAIL": "aoni@example.com",
    }
    for args in (
        ["init", "-q", "-b", "master"],
        ["commit", "-q", "--allow-empty", "-m", "Initial commit"],
        ["config", "core.logAllRefUpdates", "false"],
        ["switch", "-q", "-c", branch],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    return environment


@given(parsers.parse('a clone of a repository whose default branch is "{branch}"'), target_fixture="environment")
def clone_on_default_branch(workspace, branch):
    environment = {
        **os.environ,
        "GIT_AUTHOR_NAME": "aoni",
        "GIT_AUTHOR_EMAIL": "aoni@example.com",
        "GIT_COMMITTER_NAME": "aoni",
        "GIT_COMMITTER_EMAIL": "aoni@example.com",
    }
    origin = workspace.parent / "origin"
    origin.mkdir()
    for directory, args in (
        (origin, ["init", "-q", "-b", branch]),
        (origin, ["commit", "-q", "--allow-empty", "-m", "Initial commit"]),
        (workspace, ["clone", "-q", str(origin), "."]),
    ):
        subprocess.run(["git", *args], cwd=directory, env=environment, check=True, capture_output=True)
    return environment


@given("a git repository on a detached HEAD", target_fixture="environment")
def git_repository_on_detached_head(workspace):
    environment = {
        **os.environ,
        "GIT_AUTHOR_NAME": "aoni",
        "GIT_AUTHOR_EMAIL": "aoni@example.com",
        "GIT_COMMITTER_NAME": "aoni",
        "GIT_COMMITTER_EMAIL": "aoni@example.com",
    }
    for args in (
        ["init", "-q", "-b", "master"],
        ["commit", "-q", "--allow-empty", "-m", "Initial commit"],
        ["switch", "-q", "--detach"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    return environment


@given("a directory that is not a git repository", target_fixture="environment")
def directory_outside_git(workspace):
    return {**os.environ, "GIT_CEILING_DIRECTORIES": str(workspace.parent)}


@given("the scope of the change has been agreed")
def scope_agreed(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "agree"],
        cwd=workspace,
        env=environment,
        input=json.dumps(AGREED_DECISIONS),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the scope of the change has been agreed with skip_human_review {value}"))
def scope_agreed_with_skip_human_review(aoni_binary, workspace, environment, value):
    result = subprocess.run(
        [str(aoni_binary), "agree"],
        cwd=workspace,
        env=environment,
        input=json.dumps({**AGREED_DECISIONS, "skip_human_review": json.loads(value)}),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given("a question has been asked")
def question_asked(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "ask"],
        cwd=workspace,
        env=environment,
        input=json.dumps(QUESTION),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given("the question has been answered")
def question_answered(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "answer"],
        cwd=workspace,
        env=environment,
        input=json.dumps(ANSWER),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given("the work of the change has been declared done")
def work_declared_done(aoni_binary, workspace, environment):
    mark_for_review(workspace)
    result = subprocess.run(
        [str(aoni_binary), "guard", "task"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given("the checks of the change have failed beyond the budget")
def checks_failed_beyond_budget(aoni_binary, workspace, environment):
    """Moves the change from Editing to Stuck: a budget of no failed run, and a check "lint" that fails once."""
    settings = workspace / ".shampoo" / "settings.toml"
    settings.parent.mkdir(parents=True, exist_ok=True)
    settings.write_text("[state-machine.harness-repair]\nmax-failed-attempts = 0\n")
    script = workspace / "scripts" / "lint.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text("#!/bin/sh\necho 'found TODO'\nexit 1\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / "lint.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text('command = "scripts/lint.sh"\n')
    result = subprocess.run(
        [str(aoni_binary), "guard", "task"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 1, result.stderr


@given("the must findings of the reviews have not converged")
def reviews_not_converged(aoni_binary, workspace, environment):
    """Moves the change from Editing to Stuck: a budget of no charged review, and two reviews of one must finding.

    Each review is followed by a fix of the line the must finding is at, so that neither it nor a must finding
    of the next review at that line is late (#491).
    """
    settings = workspace / ".shampoo" / "settings.toml"
    settings.parent.mkdir(parents=True, exist_ok=True)
    settings.write_text("[state-machine.review]\nmax-failed-attempts = 0\n")
    mark_for_review(workspace)
    for _ in range(2):
        for arguments, given in ((["guard", "task"], None), (["review"], json.dumps({"findings": [FINDINGS["must"]]}))):
            result = subprocess.run(
                [str(aoni_binary), *arguments],
                cwd=workspace,
                env=environment,
                input=given,
                capture_output=True,
                text=True,
            )
            assert result.returncode == 0, result.stderr
        fix_must_finding(workspace, environment)


@given(parsers.parse("the human's choice to {choice} has been recorded"))
def choice_recorded(aoni_binary, workspace, environment, choice):
    result = subprocess.run(
        [str(aoni_binary), "answer"],
        cwd=workspace,
        env=environment,
        input=json.dumps({**ANSWER, "choice": choice}),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given("the review has found no findings")
def review_found_no_findings(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "review"],
        cwd=workspace,
        env=environment,
        input=json.dumps({"findings": []}),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given("the change has been approved")
def change_approved(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "approve"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given('the ledger holds the approval without "by"')
def approval_without_by(workspace, environment):
    """Rewrites the one approval of the ledger as aoni recorded it before it recorded who gave it (#350), which was before it named the rules (#414)."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    (approval,) = (Path(common) / "aoni" / "changes").rglob("approvals/*.json")
    record = json.loads(approval.read_text())
    del record["by"]
    record.pop("rules", None)
    approval.write_text(json.dumps(record) + "\n")


@given('the ledger holds the approval by the rules without "rules"')
def approval_by_rules_without_rules(workspace, environment):
    """Rewrites the one approval of the ledger as aoni recorded an approval by the rules before it named them (#414)."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    (approval,) = (Path(common) / "aoni" / "changes").rglob("approvals/*.json")
    record = json.loads(approval.read_text())
    assert record["by"] == "rule", record
    del record["rules"]
    approval.write_text(json.dumps(record) + "\n")


@given("the ledger holds the review without its tree")
def review_without_tree(workspace, environment):
    """Rewrites the one review of the ledger as aoni recorded it before it kept the tree of each review (#491)."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    (review,) = (Path(common) / "aoni" / "changes").rglob("reviews/*.json")
    record = json.loads(review.read_text())
    del record["tree"]
    review.write_text(json.dumps(record) + "\n")


@given('the ledger holds the last agreement without "why" and "why_not"')
def agreement_without_reasons(workspace, environment):
    """Rewrites the agreement aoni agree recorded last as aoni recorded it before it took "why" and "why_not" (#668).

    The first agreement of a change is decisions.json, and each agreed again after a rescope is rescopes/<n>.json.
    """
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    (decisions,) = (Path(common) / "aoni" / "changes").rglob("decisions.json")
    agreement = max(decisions.parent.glob("rescopes/*.json"), key=lambda path: int(path.stem), default=decisions)
    record = json.loads(agreement.read_text())
    del record["why"]
    del record["why_not"]
    agreement.write_text(json.dumps(record) + "\n")


def creation(workspace, environment, branch):
    """Gives the date in the reflog and the commit of the creation of branch."""
    reflog = subprocess.run(
        ["git", "log", "--walk-reflogs", "--date=raw", "--format=%gd %H", f"refs/heads/{branch}", "--"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout
    entry, commit = reflog.splitlines()[-1].rsplit(" ", 1)
    return entry.removeprefix(f"{branch}@{{").removesuffix("}"), commit


@given(parsers.parse('the branch "{branch}" has been deleted and created again from the same commit a day later'))
def branch_recreated(workspace, environment, branch):
    later = {**environment, "GIT_COMMITTER_DATE": f"{int(time.time()) + 24 * 60 * 60} +0000"}
    _, commit = creation(workspace, environment, branch)
    for args, env in (
        (["switch", "-q", "--detach", commit], environment),
        (["branch", "-q", "-D", branch], environment),
        (["switch", "-q", "-c", branch], later),
    ):
        subprocess.run(["git", *args], cwd=workspace, env=env, check=True, capture_output=True)


@given(parsers.parse('the branch "{branch}" has been deleted and created again from the same commit in the same second'))
def branch_recreated_in_same_second(workspace, environment, branch):
    created, commit = creation(workspace, environment, branch)
    same_second = {**environment, "GIT_COMMITTER_DATE": created}
    for args, env in (
        (["switch", "-q", "--detach", commit], environment),
        (["branch", "-q", "-D", branch], environment),
        (["switch", "-q", "-c", branch], same_second),
    ):
        subprocess.run(["git", *args], cwd=workspace, env=env, check=True, capture_output=True)


@when(parsers.parse('the agent runs "aoni {arguments}"'), target_fixture="result")
def run_aoni(aoni_binary, workspace, environment, arguments):
    """Runs aoni, failing the scenario with TimeoutExpired should it not end within a minute, as a wait may not."""
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
        timeout=60,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with no input'), target_fixture="result")
def run_aoni_with_no_input(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input="",
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with the input {given}'), target_fixture="result")
def run_aoni_with_input(aoni_binary, workspace, environment, arguments, given):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=given,
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" leaving stdin open'), target_fixture="result")
def run_leaving_stdin_open(aoni_binary, workspace, environment, arguments):
    with tempfile.TemporaryFile("w+") as stdout, tempfile.TemporaryFile("w+") as stderr:
        started = time.monotonic()
        process = subprocess.Popen(
            [str(aoni_binary), *arguments.split()],
            cwd=workspace,
            env=environment,
            stdin=subprocess.PIPE,
            stdout=stdout,
            stderr=stderr,
            text=True,
        )
        try:
            process.wait(timeout=20)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()
        elapsed = time.monotonic() - started
        process.stdin.close()
        stdout.seek(0)
        stderr.seek(0)
        result = subprocess.CompletedProcess(process.args, process.returncode, stdout.read(), stderr.read())
    result.elapsed = elapsed
    return result


@given(
    parsers.re(r'a git repository with (?P<files>"[^"]+"(?: and "[^"]+")*) committed on the branch "(?P<branch>[^"]+)"'),
    target_fixture="environment",
)
def git_repository_with_files(workspace, files, branch):
    environment = {
        **os.environ,
        "GIT_AUTHOR_NAME": "aoni",
        "GIT_AUTHOR_EMAIL": "aoni@example.com",
        "GIT_COMMITTER_NAME": "aoni",
        "GIT_COMMITTER_EMAIL": "aoni@example.com",
    }
    for name in re.findall(r'"([^"]+)"', files):
        (workspace / name).parent.mkdir(parents=True, exist_ok=True)
        (workspace / name).write_text("first\n")
    for args in (
        ["init", "-q", "-b", branch],
        ["add", "-A"],
        ["commit", "-q", "-m", "Initial commit"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    return environment


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" with human review "(?P<human_review>[^"]+)" on "(?P<path>[^"]+)" '
        r'that (?P<outcome>applies|does not apply) committed on the branch "(?P<branch>[^"]+)"'
    )
)
def rule_committed(workspace, environment, rule, human_review, path, outcome, branch):
    check = workspace / ".shampoo" / "checks" / f"{rule}.toml"
    check.parent.mkdir(parents=True, exist_ok=True)
    check.write_text(f'command = "exit {RULE_CHECK_EXITS[outcome]}"\n')
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'Changes to {path} need no human review.')}\n"
        f"check = {json.dumps(rule)}\n"
        f"paths = [{json.dumps(path)}]\n"
        f"human_review = {json.dumps(human_review)}\n"
        f"judge = {RULE_JUDGE}\n"
    )
    for args in (
        ["switch", "-q", branch],
        ["add", "-A"],
        ["commit", "-q", "-m", f"Add the rule {rule}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(
    parsers.parse(
        'a rule "{rule}" with human review "{human_review}" on "{path}" '
        'whose check exits {code:d} committed on the branch "{branch}"'
    )
)
def rule_with_check_exit_committed(workspace, environment, rule, human_review, path, code, branch):
    check = workspace / ".shampoo" / "checks" / f"{rule}.toml"
    check.parent.mkdir(parents=True, exist_ok=True)
    check.write_text(f'command = "exit {code}"\n')
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'Changes to {path} need no human review.')}\n"
        f"check = {json.dumps(rule)}\n"
        f"paths = [{json.dumps(path)}]\n"
        f"human_review = {json.dumps(human_review)}\n"
        f"judge = {RULE_JUDGE}\n"
    )
    for args in (
        ["switch", "-q", branch],
        ["add", "-A"],
        ["commit", "-q", "-m", f"Add the rule {rule}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse('a settings file committed on the branch with'))
def settings_file(workspace, environment, docstring):
    """Commits docstring as .shampoo/settings.toml on the current branch."""
    path = workspace / ".shampoo" / "settings.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(f"{docstring}\n")
    for args in (
        ["add", "--", str(path)],
        ["commit", "-q", "-m", "Add the settings"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse('a settings file committed on the branch "{branch}" with'))
def settings_file_on_branch(workspace, environment, branch, docstring):
    """Commits docstring as .shampoo/settings.toml on branch, then switches back to the branch checked out."""
    current = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    subprocess.run(["git", "switch", "-q", branch], cwd=workspace, env=environment, check=True, capture_output=True)
    settings_file(workspace, environment, docstring)
    subprocess.run(["git", "switch", "-q", current], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse("a settings file committed on the branch with the line {line}"))
def settings_file_with_line(workspace, environment, line):
    """Commits line alone as .shampoo/settings.toml on the current branch."""
    path = workspace / ".shampoo" / "settings.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(f"{line}\n")
    for args in (
        ["add", "--", str(path)],
        ["commit", "-q", "-m", "Add the settings"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given("the settings file changed in the working tree with")
def settings_file_changed(workspace, docstring):
    """Writes docstring as .shampoo/settings.toml in the working tree, leaving it uncommitted."""
    (workspace / ".shampoo" / "settings.toml").write_text(f"{docstring}\n")


@given("the settings file deleted from the working tree")
def settings_file_deleted(workspace):
    """Deletes .shampoo/settings.toml from the working tree, leaving the branch head as it is."""
    (workspace / ".shampoo" / "settings.toml").unlink()


@given("the direction of the human has been recorded")
def direction_recorded(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "answer"],
        cwd=workspace,
        env=environment,
        input=json.dumps(DIRECTION),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse('a check "{name}" that records that it ran'))
def check_that_records(workspace, name):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "echo {name} >> .git/checks-ran"\n')


@given(parsers.parse('a check "{name}" that needs "{need}" and records that it ran'))
def check_that_needs_and_records(workspace, name, need):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "echo {name} >> .git/checks-ran"\nneeds = [{json.dumps(need)}]\n')


@given(parsers.parse('a check "{name}" that needs both "{first}" and "{second}" and records that it ran'))
def check_that_needs_both_and_records(workspace, name, first, second):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "echo {name} >> .git/checks-ran"\nneeds = {json.dumps([first, second])}\n')


@given(parsers.parse('a check "{name}" whose command is "{command}"'))
def check_with_command(workspace, name, command):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f"command = {json.dumps(command)}\n")


@given(parsers.parse('a check "{name}" that exits {code:d}'))
def check_that_exits(workspace, name, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('a check "{name}" that prints "{output}" and exits {code:d}'))
def check_that_prints_and_exits(workspace, name, output, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\necho '{output}'\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('a check "{name}" that records that it ran, prints "{output}" and exits {code:d}'))
def check_that_records_prints_and_exits(workspace, name, output, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\necho {name} >> .git/checks-ran\necho '{output}'\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task|pr|milestone) with check "(?P<check>[^"]+)"'
    )
)
def rule_guarding_transition(workspace, rule, transition, check):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        f"judge = {TASK_FAILURE_JUDGE}\n"
    )


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task) with check "(?P<check>[^"]+)"'
        r" and (?P<counts>(?:budget|stop|exceptions) = .+)"
    )
)
def rule_with_counts(workspace, rule, transition, check, counts):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        f"judge = {TASK_FAILURE_JUDGE}\n"
        f"{counts}\n"
    )


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task) with check "(?P<check>[^"]+)"'
        r' whose judge prints "(?P<output>[^"]+)" and exits (?P<code>\d+)'
    )
)
def rule_with_judge_command(workspace, rule, transition, check, output, code):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The judge of the check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        f"judge = {{ command = {json.dumps(f'echo {output}; exit {code}')}, exit = {{ 1 = \"task-failure\", other = \"workflow-failure\" }} }}\n"
    )


@given(parsers.re(r"declaring done has failed (?P<count>\d+) times?"))
def declaring_done_failed(aoni_binary, workspace, environment, count):
    for _ in range(int(count)):
        result = subprocess.run(
            [str(aoni_binary), "guard", "task"],
            cwd=workspace,
            env=environment,
            capture_output=True,
            text=True,
        )
        assert result.returncode != 0, result.stdout


@given(parsers.parse('the branch "{branch}" created from "{base}"'))
def branch_created(workspace, environment, branch, base):
    subprocess.run(
        ["git", "switch", "-q", "-c", branch, base], cwd=workspace, env=environment, check=True, capture_output=True
    )


@given(parsers.parse('"{name}" changed in the working tree'))
def file_changed(workspace, name):
    (workspace / name).parent.mkdir(parents=True, exist_ok=True)
    (workspace / name).write_text("second\n")


@given(parsers.parse('"{name}" changed and committed on the branch'))
def file_changed_and_committed(workspace, environment, name):
    (workspace / name).parent.mkdir(parents=True, exist_ok=True)
    (workspace / name).write_text("second\n")
    for args in (
        ["add", "--", name],
        ["commit", "-q", "-m", f"Change {name}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse('"{name}" changed and committed on the branch as "{subject}"'))
def file_changed_and_committed_as(workspace, environment, name, subject):
    (workspace / name).parent.mkdir(parents=True, exist_ok=True)
    (workspace / name).write_text("second\n")
    for args in (
        ["add", "--", name],
        ["commit", "-q", "-m", subject],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given("the last commit on the branch has been reverted")
def last_commit_reverted(workspace, environment):
    subprocess.run(
        ["git", "revert", "--no-edit", "HEAD"], cwd=workspace, env=environment, check=True, capture_output=True
    )


@given("the fixup commits have been squashed with git rebase --autosquash")
def fixup_commits_autosquashed(workspace, environment):
    subprocess.run(
        ["git", "-c", "sequence.editor=:", "rebase", "-q", "--interactive", "--autosquash", "master"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )


@then(parsers.parse('stderr names the commit "{subject}"'))
def stderr_names_commit(workspace, environment, result, subject):
    commits = subprocess.run(
        ["git", "log", "--format=%H %s"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.splitlines()
    commit = next(line.split(" ", 1)[0] for line in commits if line.split(" ", 1)[1] == subject)
    words = [word.strip(":,;()[]'\"") for word in result.stderr.split()]
    assert subject in result.stderr
    assert any(len(word) >= 7 and commit.startswith(word) for word in words), result.stderr


@given("the approved commit has been recorded", target_fixture="approved_commit")
def approved_commit_recorded(workspace, environment):
    return subprocess.run(
        ["git", "rev-parse", "HEAD"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()


@when("the branch head is reset to the approved commit")
def branch_head_reset_to_approved_commit(workspace, environment, approved_commit):
    subprocess.run(
        ["git", "reset", "-q", "--hard", approved_commit],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )


@then(parsers.parse('the check "{name}" has run once'))
def check_ran_once(workspace, name):
    assert (workspace / ".git" / "checks-ran").read_text().split() == [name]


@then(parsers.parse('the check "{name}" has not run'))
def check_has_not_run(workspace, name):
    record = workspace / ".git" / "checks-ran"
    assert name not in (record.read_text().split() if record.exists() else [])


@then(parsers.parse("the exit code is {code:d}"))
def exit_code_is(result, code):
    assert result.returncode == code, result.stderr


@then('aoni has run no "gh"')
def gh_not_run(fake_gh):
    assert fake_calls(fake_gh) == []


@then("stdout is empty")
def stdout_is_empty(result):
    assert result.stdout == ""


@then(parsers.parse('stdout contains "{text}"'))
def stdout_contains(result, text):
    assert text in result.stdout, result.stdout


@then("stderr is not empty")
def stderr_is_not_empty(result):
    assert result.stderr != ""


@then("stderr is empty")
def stderr_is_empty(result):
    assert result.stderr == "", result.stderr


@then(parsers.parse('stderr contains "{text}"'))
def stderr_contains(result, text):
    assert text in result.stderr


@then(parsers.parse('stderr does not contain "{text}"'))
def stderr_does_not_contain(result, text):
    assert text not in result.stderr, result.stderr


@then(parsers.parse('"aoni next" still reports the state "{state}"'))
def next_still_reports(aoni_binary, workspace, environment, state):
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["state"] == state


@then(parsers.parse('"aoni next" still reports the state "{state}" once the settings file is removed'))
def next_still_reports_without_settings(aoni_binary, workspace, environment, state):
    (workspace / ".shampoo" / "settings.toml").unlink()
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["state"] == state


@then(parsers.parse('"aoni next" reports the state "{state}"'))
def next_reports(aoni_binary, workspace, environment, state):
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["state"] == state


@then('"aoni next" reports as "approval" the tree of the branch head')
def next_reports_approval(aoni_binary, workspace, environment):
    tree = subprocess.run(
        ["git", "rev-parse", "HEAD^{tree}"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["approval"] == tree


def run_review(aoni_binary, workspace, environment, review):
    return subprocess.run(
        [str(aoni_binary), "review"],
        cwd=workspace,
        env=environment,
        input=review,
        capture_output=True,
        text=True,
    )


def listed_findings(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout)["findings"]


@then(parsers.re(rf'"aoni next" lists the {SEVERITY} finding with id (?P<finding_id>\d+) unsettled'))
def next_lists_unsettled_finding(aoni_binary, workspace, environment, severity, finding_id):
    findings = listed_findings(aoni_binary, workspace, environment)
    assert {"id": int(finding_id), **FINDINGS[severity]} in findings, findings


def fix_must_finding(workspace, environment):
    """Commits a new line 1 of greeting, the line FINDINGS["must"] is at, as an agent commits the fix of the finding.

    A must finding at that line in the next round is then at a line the change since the review touched, so it is not late (#491).
    """
    greeting = workspace / "greeting"
    greeting.write_text(f"{greeting.read_text().splitlines()[0]} fixed\n")
    for args in (
        ["add", "--", "greeting"],
        ["commit", "-q", "-m", "Fix greeting"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


def must_of_the_round(aoni_binary, workspace, environment):
    """Gives FINDINGS["must"] as the reviewer of the round aoni next gives finds it, so that it is not late (#491).

    It repeats the must finding of the latest review when there is one, as the prompt asks of a must finding left
    unfixed; otherwise it is placed at the first line the change of the round adds, which in the first round of
    a branch of git_repository_on_branch is the line 1 of greeting.
    """
    result = subprocess.run([str(aoni_binary), "next"], cwd=workspace, env=environment, capture_output=True, text=True)
    assert result.returncode == 0, result.stderr
    given = json.loads(result.stdout)
    musts = [finding["id"] for finding in given.get("findings", []) if finding["severity"] == "must"]
    if musts:
        return {**FINDINGS["must"], "repeats": musts[0]}
    patch = subprocess.run(
        ["git", "diff", "--unified=0", "--no-renames", "--no-color", given["change"]["from"], given["change"]["to"], "--"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout
    file, added = None, None
    for line in patch.splitlines():
        if line.startswith("+++ b/"):
            file = line[len("+++ b/"):]
        hunk = re.match(r"@@ -\S+ \+(\d+)(?:,(\d+))? @@", line)
        if hunk and hunk[2] != "0":
            added = {"file": file, "line": int(hunk[1])}
            break
    assert added, patch
    return {**FINDINGS["must"], "at": [added]}


@given(parsers.re(rf"the review has found an? {SEVERITY} finding"))
def review_found_finding(aoni_binary, workspace, environment, severity):
    finding = must_of_the_round(aoni_binary, workspace, environment) if severity == "must" else FINDINGS[severity]
    result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))
    assert result.returncode == 0, result.stderr


@given(parsers.re(r"the review has found an? (?P<first>must|imo) finding and a nit finding"))
def review_found_finding_and_nit_finding(aoni_binary, workspace, environment, first):
    review = {"findings": [FINDINGS[first], FINDINGS["nit"]]}
    result = run_review(aoni_binary, workspace, environment, json.dumps(review))
    assert result.returncode == 0, result.stderr


@given(parsers.re(r"the finding (?P<finding_id>\d+) has been settled as (?P<resolution>accepted|declined)"))
def finding_settled(aoni_binary, workspace, environment, finding_id, resolution):
    result = subprocess.run(
        [str(aoni_binary), "review", "--resolve", finding_id, resolution],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given(parsers.re(r'the finding (?P<finding_id>\d+) has been disputed because "(?P<reason>[^"]+)"'))
def finding_disputed(aoni_binary, workspace, environment, finding_id, reason):
    result = subprocess.run(
        [str(aoni_binary), "review", "--dispute", finding_id],
        cwd=workspace,
        env=environment,
        input=json.dumps({"reason": reason}),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given(parsers.re(r"the finding (?P<finding_id>\d+) has been kept by (?P<reviews>\d+) reviews? after its dispute"))
def finding_kept(aoni_binary, workspace, environment, finding_id, reviews):
    """Declares the work done and records a review whose one must finding repeats the finding, as many times as given.

    The first of these reviews keeps the disputed finding, and each later one keeps the finding kept before it.
    """
    for _ in range(int(reviews)):
        work_declared_done(aoni_binary, workspace, environment)
        review = {"findings": [{**FINDINGS["must"], "repeats": int(finding_id)}]}
        result = run_review(aoni_binary, workspace, environment, json.dumps(review))
        assert result.returncode == 0, result.stderr


@then(parsers.re(rf'"aoni next" lists the {SEVERITY} finding with id (?P<finding_id>\d+) kept'))
def next_lists_kept_finding(aoni_binary, workspace, environment, severity, finding_id):
    """The finding repeats one of the review before, so it is listed with its "repeats", whichever finding that is."""
    listed = {finding["id"]: finding for finding in listed_findings(aoni_binary, workspace, environment)}
    finding = listed.get(int(finding_id), {})
    assert {"id": int(finding_id), **FINDINGS[severity], "kept": True} | {"repeats": finding.get("repeats")} == finding, listed


@then(parsers.re(rf'"aoni next" lists the {SEVERITY} finding with id (?P<finding_id>\d+) disputed because "(?P<reason>[^"]+)"'))
def next_lists_disputed_finding(aoni_binary, workspace, environment, severity, finding_id, reason):
    findings = listed_findings(aoni_binary, workspace, environment)
    assert {"id": int(finding_id), **FINDINGS[severity], "dispute": reason} in findings, findings


@then(
    parsers.re(
        rf'"aoni next" lists the {SEVERITY} finding with id (?P<finding_id>\d+) settled as (?P<resolution>accepted|declined)'
    )
)
def next_lists_settled_finding(aoni_binary, workspace, environment, severity, finding_id, resolution):
    findings = listed_findings(aoni_binary, workspace, environment)
    assert {"id": int(finding_id), **FINDINGS[severity], "resolution": resolution} in findings, findings


@then(parsers.re(rf'"aoni next" lists only the {SEVERITY} finding with id (?P<finding_id>\d+) unsettled'))
def next_lists_only_unsettled_finding(aoni_binary, workspace, environment, severity, finding_id):
    findings = listed_findings(aoni_binary, workspace, environment)
    assert findings == [{"id": int(finding_id), **FINDINGS[severity]}], findings


def open_threads(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout)["threads"]


def open_thread(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert [listed["id"] for listed in threads] == [thread], threads
    return threads[0]


def thread_of(comment, thread, *entries):
    return {"id": thread, "at": comment["at"], "entries": [{"answer": comment["answer"]}, *entries]}


@given("the human's comment on a line has been recorded")
def comment_recorded(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "answer"],
        cwd=workspace,
        env=environment,
        input=json.dumps(COMMENT),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the agent's reply to thread {thread:d} that takes the stance {stance} has been recorded"))
def reply_recorded(aoni_binary, workspace, environment, thread, stance):
    result = subprocess.run(
        [str(aoni_binary), "review", "--reply", str(thread)],
        cwd=workspace,
        env=environment,
        input=json.dumps(REPLIES[stance]),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the human's resolution of thread {thread:d} has been recorded"))
def resolution_recorded(aoni_binary, workspace, environment, thread):
    result = subprocess.run(
        [str(aoni_binary), "answer"],
        cwd=workspace,
        env=environment,
        input=json.dumps({**RESOLUTION, "thread": thread}),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@then(parsers.parse('"aoni next" lists thread {thread:d} open with the human\'s comment alone'))
def next_lists_comment_alone(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread)], threads


@then(
    parsers.parse(
        '"aoni next" lists thread {thread:d} open with the human\'s comment and the reply that takes the stance {stance}'
    )
)
def next_lists_comment_and_reply(aoni_binary, workspace, environment, thread, stance):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread, REPLIES[stance])], threads


@then(parsers.parse('"aoni next" lists thread {thread:d} open, breaking the policy "{policy}"'))
def next_lists_thread_breaking(aoni_binary, workspace, environment, thread, policy):
    listed = open_thread(aoni_binary, workspace, environment, thread)
    assert listed.get("severity") == "must", listed
    assert listed.get("policy") == policy, listed


@then('"aoni next" lists no open thread')
def next_lists_no_open_thread(aoni_binary, workspace, environment):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [], threads


@then(parsers.parse('stdout is JSON whose "{key}" is "{value}"'))
def stdout_json_field_is(result, key, value):
    assert json.loads(result.stdout)[key] == value


@then(parsers.parse('stdout is JSON whose "{key}" contains "{text}"'))
def stdout_json_field_contains(result, key, text):
    assert text in json.loads(result.stdout)[key], result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" is'))
def stdout_json_field_is_document(result, key, docstring):
    assert json.loads(result.stdout)[key] == json.loads(docstring)


@then(parsers.parse('stdout is JSON whose "{key}" is {value:d}'))
def stdout_json_field_is_number(result, key, value):
    assert json.loads(result.stdout)[key] == value, result.stdout


@then(parsers.parse('stdout is JSON without "{key}"'))
def stdout_json_without(result, key):
    assert key not in json.loads(result.stdout), result.stdout


def commit(workspace, environment, revision="HEAD"):
    """Gives revision as gh gives a commit of a pull request: its sha and its committer date in UTC."""
    oid, committed = subprocess.run(
        ["git", "show", "-s", "--format=%H %ct", revision],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.split()
    committed_date = datetime.fromtimestamp(int(committed), timezone.utc)
    return {"oid": oid, "committedDate": committed_date.strftime("%Y-%m-%dT%H:%M:%SZ")}


def changed_files(workspace, environment, revision="HEAD"):
    """Gives the paths that revision changes since it left master, as gh gives the files of a pull request."""
    return subprocess.run(
        ["git", "diff", "--name-only", f"master...{revision}"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.split()


def pull_request(branch, state, commits, head=UPSTREAM, created=None, base="master", files=(), number=1):
    """Makes the pull request number of branch with commits, oldest first, to base of UPSTREAM from the repository head.

    head is given as "<owner>/<name>". It is created now unless created gives the time in seconds. files are the
    paths it changes, as gh gives them. An open one can be merged, "mergeable": "MERGEABLE"; GitHub gives
    "UNKNOWN" for any other. No review is requested on it and none given. The user "octo-agent" opened it.
    """
    created_at = datetime.fromtimestamp(time.time() if created is None else created, timezone.utc)
    owner, name = head.split("/")
    return {
        "number": number,
        "state": state,
        "headRefName": branch,
        "baseRefName": base,
        "files": [{"path": path, "additions": 1, "deletions": 0} for path in files],
        "commits": commits,
        "isCrossRepository": head != UPSTREAM,
        "headRepositoryOwner": {"id": f"U_{owner}", "login": owner},
        "headRepository": {"id": f"R_{owner}_{name}", "name": name},
        "createdAt": created_at.strftime("%Y-%m-%dT%H:%M:%SZ"),
        "mergeable": "MERGEABLE" if state == "OPEN" else "UNKNOWN",
        "reviewRequests": [],
        "reviews": [],
        "author": {"id": "U_octo-agent", "is_bot": False, "login": "octo-agent", "name": ""},
    }


@given(parsers.parse('the pull request of the branch "{branch}" is open'))
def pull_request_open(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment, "HEAD~"), commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment))])


@given(parsers.parse('the pull request of the branch "{branch}" has been merged'))
def pull_request_merged(fake_gh, workspace, environment, branch):
    write_fake_gh(fake_gh, [pull_request(branch, "MERGED", [commit(workspace, environment)])])


@given(parsers.parse('the pull request of the branch "{branch}" is open with the commit before the branch head as its last'))
def pull_request_open_before_head(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment, "HEAD~")]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment, "HEAD~"))])


@given(parsers.parse('the pull request of the branch "{branch}" is open with a commit after the branch head'))
def pull_request_open_after_head(fake_gh, workspace, environment, branch):
    after = subprocess.run(
        ["git", "commit-tree", "HEAD^{tree}", "-p", "HEAD", "-m", "Pushed from elsewhere"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    commits = [commit(workspace, environment), commit(workspace, environment, after)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment))])


@given(parsers.parse('the branch "{branch}" has no pull request'))
def no_pull_request(fake_gh, branch):
    write_fake_gh(fake_gh, [])


def update_pull_request(fake_gh, change):
    """Applies change to the one pull request the fake gh knows, as GitHub would give it from then on."""
    github = json.loads((fake_gh / "github.json").read_text())
    (pr,) = github["pull_requests"]
    change(pr)
    (fake_gh / "github.json").write_text(json.dumps(github))


@given("the pull request has been merged on GitHub")
def pull_request_merged_on_github(fake_gh):
    """Makes gh give the pull request merged, as when a human merged it before aoni next."""

    def merged(pr):
        pr["state"] = "MERGED"
        pr["mergeable"] = "UNKNOWN"

    update_pull_request(fake_gh, merged)


def tree_of(workspace, environment, revision):
    return subprocess.run(
        ["git", "rev-parse", f"{revision}^{{tree}}"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()


def commit_titled(workspace, environment, subject):
    return subprocess.run(
        ["git", "log", "--all", "-1", "--format=%H", f"--grep=^{subject}$"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()


@then(parsers.parse('the "change" on stdout runs from the tree of the commit "{subject}"'))
def change_runs_from(workspace, environment, result, subject):
    commit = commit_titled(workspace, environment, subject)
    assert json.loads(result.stdout)["change"]["from"] == tree_of(workspace, environment, commit)


@then('the "change" on stdout runs to the tree of the branch head')
def change_runs_to_head(workspace, environment, result):
    assert json.loads(result.stdout)["change"]["to"] == tree_of(workspace, environment, "HEAD")


@then(parsers.parse('the "change" on stdout runs to the tree of the commit "{subject}"'))
def change_runs_to(workspace, environment, result, subject):
    commit = commit_titled(workspace, environment, subject)
    assert json.loads(result.stdout)["change"]["to"] == tree_of(workspace, environment, commit)


@then(parsers.parse('the ref "{record}" of the change points at a commit whose tree is the tree of the commit "{subject}"'))
def ref_of_change_keeps_tree(workspace, environment, record, subject):
    """Reads refs/aoni/changes/<branch>/<change>/<record>, where <change> names the ledger of the change.

    The ledger of the change is the one directory under .git/aoni/changes/<branch>, so the ref and the
    record it keeps the tree of share the path below the branch, as reviews/0 and reviews/0.json do.
    """

    def git(*args):
        return subprocess.run(
            ["git", *args], cwd=workspace, env=environment, check=True, capture_output=True, text=True
        ).stdout.strip()

    branch = git("branch", "--show-current")
    common = Path(workspace) / git("rev-parse", "--git-common-dir")
    (change,) = [entry.name for entry in (common / "aoni" / "changes" / branch).iterdir() if entry.is_dir()]
    ref = f"refs/aoni/changes/{branch}/{change}/{record}"
    assert git("for-each-ref", "--format=%(objecttype)", ref) == "commit", ref
    assert git("rev-parse", f"{ref}^{{tree}}") == tree_of(workspace, environment, commit_titled(workspace, environment, subject))


@then(parsers.parse('the "prompt" on stdout contains "{text}"'))
def prompt_contains(result, text):
    prompt = json.loads(result.stdout)["prompt"]
    assert text in prompt, prompt


@then(parsers.parse('the "prompt" on stdout does not contain "{text}"'))
def prompt_does_not_contain(result, text):
    prompt = json.loads(result.stdout)["prompt"]
    assert text not in prompt, prompt


@then(parsers.parse('the "prompt" on stdout has "{first}" before "{second}"'))
def prompt_has_before(result, first, second):
    prompt = json.loads(result.stdout)["prompt"]
    assert first in prompt and second in prompt, prompt
    assert prompt.index(first) < prompt.index(second), prompt


WORKFLOW_JOBS = """jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - run: "true"
"""


def commit_workflow(workspace, environment, file, content):
    """Commits the workflow file .github/workflows/<file> on the current branch."""
    path = workspace / ".github" / "workflows" / file
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content)
    for args in (
        ["add", "--", str(path)],
        ["commit", "-q", "-m", f"Add the workflow {file}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse('a workflow "{name}" on pull requests committed on the branch'))
def workflow_on_pull_requests(workspace, environment, name):
    commit_workflow(workspace, environment, f"{name}.yml", f"name: {name}\non:\n  pull_request:\n{WORKFLOW_JOBS}")


@given(parsers.parse('a workflow "{name}" on pushes committed on the branch'))
def workflow_on_pushes(workspace, environment, name):
    commit_workflow(workspace, environment, f"{name}.yml", f"name: {name}\non:\n  push:\n{WORKFLOW_JOBS}")


@given(parsers.parse('a workflow file "{file}" committed on the branch with'))
def workflow_file(workspace, environment, file, docstring):
    commit_workflow(workspace, environment, file, f"{docstring}\n{WORKFLOW_JOBS}")


RUN_COMMIT = r"(?P<on>the branch head|the commit before the branch head|the last commit of the pull request|a commit outside the pull request)"


def run_commit(fake_gh, workspace, environment, on):
    """Gives the sha of the commit a run or a review is on, as gh gives it."""
    if on == "the last commit of the pull request":
        (pull_request,) = json.loads((fake_gh / "github.json").read_text())["pull_requests"]
        return pull_request["commits"][-1]["oid"]
    if on == "a commit outside the pull request":
        return subprocess.run(
            ["git", "commit-tree", "HEAD^{tree}", "-p", "HEAD~", "-m", "Pushed by an earlier change of the branch"],
            cwd=workspace,
            env=environment,
            check=True,
            capture_output=True,
            text=True,
        ).stdout.strip()
    revision = {"the branch head": "HEAD", "the commit before the branch head": "HEAD~"}[on]
    return commit(workspace, environment, revision)["oid"]


def run(workspace, environment, workflow, number, sha, status, conclusion):
    """Makes the run number of workflow on the commit sha of the current branch, as gh run list gives it."""
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    return {
        "databaseId": number,
        "workflowName": workflow,
        "headBranch": branch,
        "headSha": sha,
        "status": status,
        "conclusion": conclusion,
        "url": f"https://github.com/octo/greeting/actions/runs/{number}",
    }


@given(
    parsers.re(
        rf'the workflow "(?P<workflow>[^"]+)" has concluded "(?P<conclusion>[^"]+)" in the run (?P<number>\d+) on {RUN_COMMIT}'
    )
)
def workflow_concluded(fake_gh, workspace, environment, workflow, conclusion, number, on):
    sha = run_commit(fake_gh, workspace, environment, on)
    add_fake_run(fake_gh, run(workspace, environment, workflow, int(number), sha, "completed", conclusion))


@given(parsers.re(rf'the workflow "(?P<workflow>[^"]+)" is running in the run (?P<number>\d+) on {RUN_COMMIT}'))
def workflow_running(fake_gh, workspace, environment, workflow, number, on):
    sha = run_commit(fake_gh, workspace, environment, on)
    add_fake_run(fake_gh, run(workspace, environment, workflow, int(number), sha, "in_progress", ""))


@given(
    parsers.re(
        rf'the workflow "(?P<workflow>[^"]+)" is running in the run (?P<number>\d+) on {RUN_COMMIT} for the first '
        r'(?P<lists>\d+) times gh lists it, then has concluded "(?P<conclusion>[^"]+)"'
    )
)
def workflow_running_then_concluded(fake_gh, workspace, environment, workflow, number, on, lists, conclusion):
    """Adds a run that gh lists in progress for the first lists answers of gh run list, and concluded from then on."""
    sha = run_commit(fake_gh, workspace, environment, on)
    concluded = run(workspace, environment, workflow, int(number), sha, "completed", conclusion)
    add_fake_run(fake_gh, {**concluded, "running_for": int(lists)})


@given(
    parsers.re(
        r'(?P<bot>the bot )?"(?P<reviewer>[^"]+)" has (?P<review>approved|requested changes on|commented on) '
        r"(?P<revision>the branch head|the commit before the branch head|the last commit of the pull request) on the pull request"
        r'(?: with "(?P<body>[^"]*)")?'
    )
)
def reviewed(fake_gh, workspace, environment, bot, reviewer, review, revision, body):
    """Makes gh give the review after the others of the pull request, given on the commit, as the REST API gives it.

    A bot's login ends in "[bot]" there, and its "type" is "Bot".
    """
    state = {"approved": "APPROVED", "requested changes on": "CHANGES_REQUESTED", "commented on": "COMMENTED"}[review]
    oid = run_commit(fake_gh, workspace, environment, revision)
    user = {"login": f"{reviewer}[bot]", "type": "Bot"} if bot else {"login": reviewer, "type": "User"}
    github = json.loads((fake_gh / "github.json").read_text())
    (pull_request,) = github["pull_requests"]
    pull_request["reviews"].append(
        {
            "id": len(pull_request["reviews"]) + 1,
            "user": user,
            "body": body or "",
            "state": state,
            "submitted_at": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
            "commit_id": oid,
            "author_association": "NONE" if bot else "MEMBER",
        }
    )
    (fake_gh / "github.json").write_text(json.dumps(github))


@given('the "gh api" command fails for the reviews')
def gh_api_reviews_fails(fake_gh):
    fail_fake_reviews(fake_gh, "HTTP 502: Bad Gateway (https://api.github.com/repos/octo/greeting/pulls/1/reviews)")


@given('the "gh pr merge" command fails')
def gh_pr_merge_fails(fake_gh):
    fail_fake_pr_merge(fake_gh, "X Pull request octo/greeting#1 is not mergeable: the merge commit cannot be cleanly created.")


@given(parsers.parse("the intervals of the wait are scaled by {scale}"))
def wait_scaled(environment, scale):
    """Gives aoni the scale in AONI_WAIT_SCALE, as given, so that a wait passes without sleeping for minutes."""
    environment["AONI_WAIT_SCALE"] = scale


def transcript_path(workspace):
    """Gives the transcript of the agent, outside the working tree, as Claude Code keeps it under ~/.claude/projects."""
    return workspace.parent / "transcript.jsonl"


def subagents_path(workspace):
    """Gives the directory of the transcripts of the subagents, which Claude Code keeps beside the transcript, named after it without its extension."""
    return transcript_path(workspace).with_suffix("") / "subagents"


def subagent_transcript_path(workspace):
    return subagents_path(workspace) / "agent-a1b2c3d4e5f6a7b8c.jsonl"


def message(input, creation, read, output):
    """Gives one line of an assistant message using the tokens given, as Claude Code writes it now."""
    entry = {
        "type": "assistant",
        "uuid": secrets.token_hex(16),
        "timestamp": datetime.now(timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z"),
        "message": {
            "id": f"msg_{secrets.token_hex(12)}",
            "type": "message",
            "role": "assistant",
            "model": "claude-opus-4-5",
            "content": [{"type": "text", "text": "Done."}],
            "usage": {
                "input_tokens": int(input),
                "cache_creation_input_tokens": int(creation),
                "cache_read_input_tokens": int(read),
                "output_tokens": int(output),
            },
        },
    }
    return json.dumps(entry) + "\n"


def run_with_input(aoni_binary, workspace, environment, arguments, given):
    return subprocess.run(
        [str(aoni_binary), *arguments],
        cwd=workspace,
        env=environment,
        input=given,
        capture_output=True,
        text=True,
    )


def stopped(result):
    """Asserts that aoni hook task answered the stop, whatever its guard decided, without failing itself."""
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["code"] != 2, result.stdout


def stop_input(path):
    return json.dumps(
        {
            "session_id": secrets.token_hex(16),
            "transcript_path": str(path),
            "hook_event_name": "Stop",
            "stop_hook_active": False,
        }
    )


@given(parsers.re("a transcript with a message using " + USAGE))
def transcript_with_message(workspace, input, creation, read, output):
    """Writes the lines of the start of a session that use no tokens, then the message."""
    transcript_path(workspace).write_text(SESSION.read_text() + message(input, creation, read, output))


@given(parsers.re("a subagent transcript with a message using " + USAGE))
def subagent_transcript_with_message(workspace, input, creation, read, output):
    subagent_transcript_path(workspace).parent.mkdir(parents=True, exist_ok=True)
    subagent_transcript_path(workspace).write_text(message(input, creation, read, output))


@given(parsers.re("the transcript writes the message again using " + USAGE))
def transcript_writes_message_again(workspace, input, creation, read, output):
    """Adds a line of the id of the last message, with its own uuid and the usage given, as Claude Code writes a later part of a message."""
    last = json.loads(transcript_path(workspace).read_text().splitlines()[-1])
    entry = json.loads(message(input, creation, read, output))
    entry["message"]["id"] = last["message"]["id"]
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(json.dumps(entry) + "\n")


@given(parsers.re("the transcript adds a message using " + USAGE))
def transcript_adds_message(workspace, input, creation, read, output):
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(message(input, creation, read, output))


@given("the agent has stopped with the transcript")
def stopped_with_transcript(aoni_binary, workspace, environment):
    stopped(run_with_input(aoni_binary, workspace, environment, ["hook", "task"], stop_input(transcript_path(workspace))))


@given("the agent has stopped with a subagent transcript that cannot be read")
def stopped_with_unreadable_subagent_transcript(aoni_binary, workspace, environment):
    """Puts as the subagent transcript a directory, which cannot be read as a file, and asserts that the stop failed as aoni fails."""
    subagent_transcript_path(workspace).mkdir(parents=True)
    result = run_with_input(aoni_binary, workspace, environment, ["hook", "task"], stop_input(transcript_path(workspace)))
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["code"] == 2, result.stdout


@given("the subagent transcript has been removed")
def subagent_transcript_removed(workspace):
    subagent_transcript_path(workspace).rmdir()


@given("the change has come to an open pull request")
def change_at_open_pull_request(aoni_binary, workspace, environment, fake_gh):
    """Takes the change from AgentReview, where its stops left it, through a review with no findings and the approval of the human to an open pull request."""
    assert run_with_input(aoni_binary, workspace, environment, ["review"], json.dumps({"findings": []})).returncode == 0
    assert run_with_input(aoni_binary, workspace, environment, ["approve"], None).returncode == 0
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", [commit(workspace, environment)], files=changed_files(workspace, environment))])


def recorded(workspace, environment, branch):
    """Gives the one record of the measures of the change of branch, which aoni keeps in the git common directory."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    records = [json.loads(path.read_text()) for path in sorted((Path(common) / "aoni" / "statistics").glob("*.json"))]
    of_change = [record for record in records if record.get("change") == branch and "creation" in record]
    assert len(of_change) == 1, records
    return of_change[0]


@then(parsers.parse('the measures recorded for the change "{branch}" hold "{measure}" at {value:d}'))
def recorded_measure(workspace, environment, branch, measure, value):
    record = recorded(workspace, environment, branch)
    assert record.get(measure) == value, record


@then(parsers.re(r'the measures recorded for the change "(?P<branch>[^"]+)" hold ' + USAGE))
def recorded_tokens(workspace, environment, branch, input, creation, read, output):
    want = {"input": int(input), "cache-creation": int(creation), "cache-read": int(read), "output": int(output)}
    record = recorded(workspace, environment, branch)
    assert record.get("tokens") == want, record


NAMES = r'(?P<names>"[^"]+"(?:, "[^"]+")*(?: and "[^"]+")?)'


SQLITE_HEADER = b"SQLite format 3\0"


def printed_records(result):
    """Gives every record on stdout, JSON Lines whose every line is one object and ends with a line break."""
    assert result.stdout == "" or result.stdout.endswith("\n"), result.stdout
    records = [json.loads(line) for line in result.stdout.splitlines()]
    assert all(isinstance(record, dict) for record in records), result.stdout
    return records


@given(parsers.parse('the agent has run "aoni {arguments}"'), target_fixture="ran")
def aoni_has_run(aoni_binary, workspace, environment, arguments):
    """Runs aoni with no input, whatever it exits with, and gives the times just before and just after the run."""
    before = datetime.now(timezone.utc)
    subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input="",
        capture_output=True,
        text=True,
    )
    return before, datetime.now(timezone.utc)


@given(parsers.parse('the agent has run "aoni {arguments}" with the input {given_input}'), target_fixture="ran")
def aoni_has_run_with_input(aoni_binary, workspace, environment, arguments, given_input):
    """Runs aoni with the input, whatever it exits with, and gives the times just before and just after the run."""
    before = datetime.now(timezone.utc)
    run_with_input(aoni_binary, workspace, environment, arguments.split(), given_input)
    return before, datetime.now(timezone.utc)


@given(parsers.parse('the agent has run "git {arguments}"'))
def git_has_run(workspace, environment, arguments):
    subprocess.run(
        ["git", *shlex.split(arguments)], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    )


def git_common_dir(workspace, environment):
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    return Path(common)


def telemetry_files(workspace, environment):
    """Gives the path of the one SQLite database under the git common directory and its files, found by its header, not its name."""
    files = [path for path in git_common_dir(workspace, environment).rglob("*") if path.is_file()]
    (database,) = [path for path in files if path.read_bytes().startswith(SQLITE_HEADER)]
    return database, list(database.parent.glob(f"{database.name}*"))


@given("the telemetry can no longer be read or written", target_fixture="kept_telemetry")
def telemetry_broken(workspace, environment):
    """Puts a directory in place of the database of the telemetry, and gives the contents of its files by their paths."""
    database, files = telemetry_files(workspace, environment)
    kept = {path: path.read_bytes() for path in files}
    for path in files:
        path.unlink()
    database.mkdir()
    return kept


def second_worktree(workspace, environment):
    """Adds a worktree of the branch checked out in the workspace, and gives its directory."""
    worktree = workspace.parent / "worktree"
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    subprocess.run(
        ["git", "worktree", "add", "-q", "--force", str(worktree), branch],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )
    return worktree


def run_next_at_once(aoni_binary, environment, directories, times):
    """Starts aoni next as many times in each of the directories before waiting for any of the runs."""
    started = [
        subprocess.Popen(
            [str(aoni_binary), "next"],
            cwd=directory,
            env=environment,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
        )
        for _ in range(times)
        for directory in directories
    ]
    ended = [(process.communicate(timeout=60)[1], process.returncode) for process in started]
    assert ended == [("", 0)] * len(started), ended


@given(parsers.parse('"aoni next" has been run {times:d} times at the same time in each of two worktrees'))
def next_has_run_at_the_same_time(aoni_binary, workspace, environment, times):
    run_next_at_once(aoni_binary, environment, (workspace, second_worktree(workspace, environment)), times)


@then(parsers.parse('stdout does not contain "{text}"'))
def stdout_does_not_contain(result, text):
    assert text not in result.stdout, result.stdout


@given(parsers.parse('what "aoni {arguments}" prints has been noted'), target_fixture="noted")
def stdout_noted(aoni_binary, workspace, environment, arguments):
    result = subprocess.run(
        [str(aoni_binary), *arguments.split()], cwd=workspace, env=environment, capture_output=True, text=True
    )
    assert result.returncode == 0, result.stderr
    assert result.stdout != ""
    return result.stdout


@then("stdout is what was noted")
def stdout_is_noted(result, noted):
    assert result.stdout == noted, result.stdout


SHARED = "refs/aoni/telemetry/"


def git(directory, environment, *arguments, given=None):
    return subprocess.run(
        ["git", *arguments], cwd=directory, env=environment, input=given, check=True, capture_output=True, text=True
    ).stdout


def bare(workspace, remote):
    """Gives the directory of the bare repository on the disk that stands for the remote.

    It does not hold the name of the remote, so an error of git that gives the URL alone does not name the remote.
    """
    return workspace.parent / f"{remote.encode().hex()}.git"


def other_clone(workspace):
    return workspace.parent / "other"


@given(parsers.parse('the default branch of the remote "{remote}" has the settings'))
def default_branch_has_settings(workspace, environment, remote, docstring):
    maintainer = maintainer_of(workspace, environment, remote)
    settings = maintainer / ".shampoo" / "settings.toml"
    settings.parent.mkdir(exist_ok=True)
    settings.write_text(f"{docstring}\n")
    git(maintainer, environment, "add", "--", ".shampoo/settings.toml")
    git(maintainer, environment, "commit", "-q", "-m", "Change the settings")
    git(maintainer, environment, "push", "-q", "origin", "trunk")
    git(workspace, environment, "fetch", "-q", remote)


@given(parsers.parse('the default branch of the remote "{remote}" has settings that say nothing of telemetry'))
def default_branch_has_other_settings(workspace, environment, remote):
    default_branch_has_settings(workspace, environment, remote, '[orchestrator]\nmerge = "merge"')


@given(parsers.parse('the default branch of the remote "{remote}" has no settings file'))
def default_branch_has_no_settings(workspace, environment, remote):
    maintainer_of(workspace, environment, remote)


def maintainer_of(workspace, environment, remote):
    """Gives a clone of the remote on its default branch, both made here from the first commit of master when they are not there yet."""
    repository = bare(workspace, remote)
    maintainer = workspace.parent / f"maintainer-{remote}"
    if not repository.exists():
        git(workspace.parent, environment, "init", "-q", "--bare", "-b", "trunk", str(repository))
        git(repository, environment, "config", "uploadpack.allowFilter", "true")
        git(workspace, environment, "remote", "add", remote, repository.as_uri())
        git(workspace, environment, "push", "-q", remote, "master:trunk")
        git(workspace.parent, environment, "clone", "-q", repository.as_uri(), str(maintainer))
        git(workspace, environment, "fetch", "-q", remote)
        git(workspace, environment, "remote", "set-head", remote, "trunk")
    return maintainer


@given(parsers.parse('the default branch of the remote "{remote}" shares the telemetry since {day}'))
def default_branch_shares(workspace, environment, remote, day):
    default_branch_has_settings(workspace, environment, remote, f"[telemetry]\nshare-since = {day}")


@given(parsers.parse('another clone of the remote "{remote}"'))
def another_clone(workspace, environment, remote):
    git(workspace.parent, environment, "clone", "-q", bare(workspace, remote).as_uri(), str(other_clone(workspace)))


@given(parsers.parse('another clone of the remote "{remote}", made with "{option}"'))
def another_clone_made_with(workspace, environment, remote, option):
    git(workspace.parent, environment, "clone", "-q", option, bare(workspace, remote).as_uri(), str(other_clone(workspace)))


def sync(aoni_binary, clone, environment):
    return subprocess.run(
        [str(aoni_binary), "telemetry", "sync"],
        cwd=clone,
        env=environment,
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
    )


@given('the agent has run "aoni telemetry sync", which passed')
def synced(aoni_binary, workspace, environment):
    result = sync(aoni_binary, workspace, environment)
    assert (result.returncode, result.stdout) == (0, ""), result.stderr


@given('the other clone has run "aoni telemetry sync", which passed')
def other_clone_synced(aoni_binary, workspace, environment):
    synced(aoni_binary, other_clone(workspace), environment)


@given(parsers.parse('the other clone has run "git {arguments}"'))
def other_clone_ran_git(workspace, environment, arguments):
    git(other_clone(workspace), environment, *arguments.split())


@given(parsers.parse('the agent commits as "{name}" of "{address}" in the time zone "{zone}"'))
def agent_commits_as(environment, name, address, zone):
    environment.update(
        {
            "GIT_AUTHOR_NAME": name,
            "GIT_AUTHOR_EMAIL": address,
            "GIT_COMMITTER_NAME": name,
            "GIT_COMMITTER_EMAIL": address,
            "TZ": zone,
        }
    )


def share_by_hand(workspace, environment, remote, name, contents, month="2026-12"):
    """Points a ref of telemetry on the remote, of the month, at a commit with a file of each content, written with git alone."""
    repository = bare(workspace, remote)
    entries = []
    for number, content in enumerate(contents, start=1):
        blob = git(repository, environment, "hash-object", "-w", "--stdin", given=content).strip()
        entries.append(f"100644 blob {blob}\t{number:04d}.jsonl\n")
    day = git(repository, environment, "mktree", given="".join(entries)).strip()
    root = git(repository, environment, "mktree", given=f"040000 tree {day}\t29\n").strip()
    made = git(repository, environment, "commit-tree", "-m", "Add telemetry", root).strip()
    git(repository, environment, "update-ref", f"{SHARED}{month}/{name}", made)


def refs(repository, environment):
    """Gives the object each ref of the remote points at, by the name of the ref, but for those no telemetry is in.

    These are the default branch and refs/remotes/, which a mirror push of a clone leaves. Any other ref is taken for
    one of telemetry, as telemetry under another name is telemetry too.
    """
    listed = git(repository, environment, "for-each-ref", "--format=%(refname) %(objectname)")
    held = dict(line.split() for line in listed.splitlines())
    return {ref: tip for ref, tip in held.items() if ref != "refs/heads/trunk" and not ref.startswith("refs/remotes/")}


def share_as_next_clone(workspace, environment, remote, contents, month="2026-12"):
    """Writes a file of each content to the ref of a clone of its own, clone-1 for the first and one number more for each after it."""
    names = [ref.rpartition("/")[2] for ref in refs(bare(workspace, remote), environment)]
    last = max((int(name.removeprefix("clone-")) for name in names if name.startswith("clone-")), default=0)
    share_by_hand(workspace, environment, remote, f"clone-{last + 1}", contents, month)


@given(
    parsers.parse('somebody has pointed the ref "{ref}" on the remote "{remote}" at a file'), target_fixture="pointed_before"
)
def ref_pointed_at_file(workspace, environment, ref, remote):
    """Gives what the ref pointed at before, if there was one."""
    repository = bare(workspace, remote)
    before = refs(repository, environment).get(ref)
    blob = git(repository, environment, "hash-object", "-w", "--stdin", given="no commit\n").strip()
    git(repository, environment, "update-ref", ref, blob)
    return before


def write_anew(workspace, environment, remote, ref):
    """Points the ref at a commit with no parent and no file."""
    repository = bare(workspace, remote)
    empty = git(repository, environment, "mktree", given="").strip()
    git(repository, environment, "update-ref", ref, git(repository, environment, "commit-tree", "-m", "x", empty).strip())


@given(parsers.parse('the remote "{remote}" cannot be reached'))
def remote_unreachable(workspace, remote):
    bare(workspace, remote).rename(workspace.parent / f"{remote}-away")


@given(parsers.parse('the remote "{remote}" refuses every push'))
def remote_refuses(workspace, remote):
    refuse(bare(workspace, remote) / "hooks" / "pre-receive")


@given(parsers.parse('the clone has a hook that refuses every push to the remote "{remote}"'))
def clone_refuses(workspace, remote):
    """git gives the hook the name of the remote as its first argument."""
    refuse(workspace / ".git" / "hooks" / "pre-push", f'[ "$1" = "{remote}" ] || exit 0\n')


def refuse(hook, unless=""):
    hook.parent.mkdir(exist_ok=True)
    hook.write_text(f"#!/bin/sh\n{unless}exit 1\n")
    hook.chmod(0o755)


def lines_held(repository, environment):
    """Gives the lines of every file in the tree of the last commit of each ref of the remote, by ref.

    A ref that points at no commit holds none. A file that an earlier ref holds too is left out, as a clone that goes on
    under a new name takes its files along. One a ref holds twice is given twice.
    """
    seen = set()
    held = {}
    for ref in refs(repository, environment):
        assert re.fullmatch(rf"{SHARED}\d{{4}}-\d{{2}}/[^/]+", ref), ref
        earlier = frozenset(seen)
        held[ref] = []
        if git(repository, environment, "cat-file", "-t", ref).strip() != "commit":
            continue
        numbers = {}
        for entry in git(repository, environment, "ls-tree", "-r", ref).splitlines():
            meta, path = entry.split("\t")
            blob = meta.split()[2]
            day, file = path.split("/")
            numbers[day] = numbers.get(day, 0) + 1
            assert re.fullmatch(r"\d{2}", day) and file == f"{numbers[day]:04d}.jsonl", path
            seen.add(blob)
            if blob not in earlier:
                content = git(repository, environment, "cat-file", "blob", blob)
                assert content.endswith("\n"), content
                held[ref] += [json.loads(line) for line in content.splitlines()]
    return held


def remote_lines(workspace, environment, remote):
    held = lines_held(bare(workspace, remote), environment)
    for ref, lines in held.items():
        assert all(sorted(line) == ["at", "record", "seq"] for line in lines), lines
        ids = [line["record"]["id"] for line in lines]
        assert len(set(ids)) == len(ids), f"{ref} holds a record twice: {lines}"
    return [line for lines in held.values() for line in lines]


def own_records(aoni_binary, clone, environment):
    """Gives the records aoni telemetry prints in the clone."""
    return printed_records(printed(aoni_binary, clone, environment))


def printed(aoni_binary, clone, environment):
    result = subprocess.run(
        [str(aoni_binary), "telemetry"], cwd=clone, env=environment, capture_output=True, text=True
    )
    assert result.returncode == 0, result.stderr
    return result


def in_order(records):
    return sorted(json.dumps(record) for record in records)


@given(parsers.parse('the remote "{remote}" holds the records "aoni telemetry" prints, once each'))
@then(parsers.parse('the remote "{remote}" holds the records "aoni telemetry" prints, once each'))
def remote_holds_records_once(aoni_binary, workspace, environment, remote):
    """Compares the records whole, with their keys in the order they are written."""
    shared = [line["record"] for line in remote_lines(workspace, environment, remote)]
    records = own_records(aoni_binary, workspace, environment)
    assert records
    assert in_order(shared) == in_order(records)


@then(parsers.parse('the remote "{remote}" holds the records "aoni telemetry" prints'))
def remote_holds_records(aoni_binary, workspace, environment, remote):
    shared = {json.dumps(line["record"]) for line in remote_lines(workspace, environment, remote)}
    records = own_records(aoni_binary, workspace, environment)
    assert records
    assert shared == {json.dumps(record) for record in records}


@given(parsers.parse('the remote "{remote}" holds no telemetry'))
@then(parsers.parse('the remote "{remote}" holds no telemetry'))
def remote_holds_none(workspace, environment, remote):
    assert refs(bare(workspace, remote), environment) == {}


@then("the clone holds no ref of telemetry")
def clone_holds_none(workspace, environment):
    """Looks for any ref but those of branches, of remotes and of the changes aoni keeps."""
    held = git(workspace, environment, "for-each-ref", "--format=%(refname)").split()
    assert [ref for ref in held if not ref.startswith(("refs/heads/", "refs/remotes/", "refs/aoni/changes/"))] == [], held


@given(parsers.parse('the telemetry on the remote "{remote}" has been noted'), target_fixture="noted_refs")
def telemetry_noted(workspace, environment, remote):
    noted = refs(bare(workspace, remote), environment)
    assert noted
    return noted


@then(parsers.parse('the telemetry on the remote "{remote}" is what was noted'))
def telemetry_is_noted(workspace, environment, remote, noted_refs):
    assert refs(bare(workspace, remote), environment) == noted_refs


@then(parsers.parse('the refs of the telemetry noted on the remote "{remote}" are as they were'))
def noted_refs_unchanged(workspace, environment, remote, noted_refs):
    held = refs(bare(workspace, remote), environment)
    assert {ref: held.get(ref) for ref in noted_refs} == noted_refs


@then(parsers.parse('nothing in the telemetry on the remote "{remote}" contains "{text}"'))
def telemetry_does_not_contain(workspace, environment, remote, text):
    """Reads the names of the refs and all they reach: the commits, the trees with their paths and the files."""
    repository = bare(workspace, remote)
    held = refs(repository, environment)
    assert held
    reached = git(repository, environment, "rev-list", "--objects", *held.values())
    commits = git(repository, environment, "log", "--format=raw", *held.values())
    lines = "".join(json.dumps(line) for line in remote_lines(workspace, environment, remote))
    for content in (" ".join(held), reached, commits, lines):
        assert text not in content, content


@then(parsers.parse('nothing in the telemetry on the remote "{remote}" contains the name of the machine'))
def telemetry_does_not_name_machine(workspace, environment, remote):
    telemetry_does_not_contain(workspace, environment, remote, socket.gethostname())


def states_of(records, branch):
    """Gives the states recorded of the changes of the branch, in the order of the records."""
    return [record["state"] for record in records if record["type"] == "state-entry" and record["change"]["branch"] == branch]


@then(parsers.re(rf'the states recorded of the branch "(?P<branch>[^"]+)" are {NAMES}'))
def states_recorded_of(result, branch, names):
    assert states_of(printed_records(result), branch) == re.findall(r'"([^"]+)"', names), result.stdout


@then(parsers.re(rf'"aoni telemetry" prints the states {NAMES} of the branch "(?P<branch>[^"]+)"'))
def states_printed_of(aoni_binary, workspace, environment, names, branch):
    records = own_records(aoni_binary, workspace, environment)
    assert states_of(records, branch) == re.findall(r'"([^"]+)"', names), records


@then('stdout is what "aoni telemetry" prints in the other clone')
def stdout_is_that_of_other_clone(aoni_binary, workspace, environment, result):
    assert result.stdout == printed(aoni_binary, other_clone(workspace), environment).stdout


@then("stdout is")
def stdout_is(result, docstring):
    assert result.stdout == f"{docstring}\n", result.stdout
