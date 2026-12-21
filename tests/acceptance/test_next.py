import json
import os
import re
import subprocess
import time
from datetime import datetime, timezone
from decimal import Decimal
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import (
    REPO_ROOT,
    add_fake_run,
    changed_files,
    commit,
    fail_fake_pr_merge,
    fail_fake_reviews,
    fail_fake_run_list,
    fake_merges,
    pull_request,
    write_fake_gh,
)

scenarios(str(REPO_ROOT / "features" / "next.feature"))


@given(parsers.parse('a git repository with no remote whose only branch is "{branch}"'), target_fixture="environment")
def git_repository_without_remote(workspace, branch):
    environment = {
        **os.environ,
        "GIT_AUTHOR_NAME": "aoni",
        "GIT_AUTHOR_EMAIL": "aoni@example.com",
        "GIT_COMMITTER_NAME": "aoni",
        "GIT_COMMITTER_EMAIL": "aoni@example.com",
    }
    for args in (
        ["init", "-q", "-b", branch],
        ["commit", "-q", "--allow-empty", "-m", "Initial commit"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    return environment


@given(
    parsers.parse('a clone of a repository whose default branch is "{branch}", with the remote named "{remote}"'),
    target_fixture="environment",
)
def clone_with_named_remote(workspace, branch, remote):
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
        (workspace, ["clone", "-q", "-o", remote, str(origin), "."]),
    ):
        subprocess.run(["git", *args], cwd=directory, env=environment, check=True, capture_output=True)
    return environment


@given(parsers.parse('the agent has switched to a new branch "{branch}"'))
def switch_to_new_branch(workspace, environment, branch):
    subprocess.run(
        ["git", "switch", "-q", "-c", branch], cwd=workspace, env=environment, check=True, capture_output=True
    )


@given(parsers.parse('a remote "{remote}" whose default branch is "{branch}"'))
def add_remote_with_default_branch(workspace, environment, remote, branch):
    repository = workspace.parent / remote
    repository.mkdir()
    for directory, args in (
        (repository, ["init", "-q", "-b", branch]),
        (repository, ["commit", "-q", "--allow-empty", "-m", "Initial commit"]),
        (workspace, ["remote", "add", remote, str(repository)]),
        (workspace, ["fetch", "-q", remote]),
        (workspace, ["remote", "set-head", remote, "--auto"]),
    ):
        subprocess.run(["git", *args], cwd=directory, env=environment, check=True, capture_output=True)


@given(parsers.parse('the agent has switched to the branch "{branch}" of the remote "{remote}"'))
def switch_to_remote_branch(workspace, environment, branch, remote):
    subprocess.run(
        ["git", "switch", "-q", "-c", branch, "--track", f"{remote}/{branch}"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )


@given("the agent has committed on the branch")
def commit_on_branch(workspace, environment):
    subprocess.run(
        ["git", "commit", "-q", "--allow-empty", "-m", "Greet the user"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )


@given("the clone has no ref to the remote HEAD")
def clone_without_remote_head(workspace, environment):
    remotes = subprocess.run(
        ["git", "remote"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.split()
    for remote in remotes:
        subprocess.run(
            ["git", "remote", "set-head", remote, "--delete"],
            cwd=workspace,
            env=environment,
            check=True,
            capture_output=True,
        )


@then(parsers.parse('stdout is JSON whose "{key}" is'))
def stdout_json_field_is_document(result, key, docstring):
    assert json.loads(result.stdout)[key] == json.loads(docstring)


@then(parsers.parse('stdout is JSON whose "{key}" is []'))
def stdout_json_field_is_empty_list(result, key):
    assert json.loads(result.stdout)[key] == [], result.stdout


@given("every reflog entry has expired")
def reflog_expired(workspace, environment):
    subprocess.run(
        ["git", "reflog", "expire", "--expire=now", "--all"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )


@given(parsers.parse('the direction "{answer}" of the human has been recorded'))
def direction_with_answer_recorded(aoni_binary, workspace, environment, answer):
    result = subprocess.run(
        [str(aoni_binary), "answer"],
        cwd=workspace,
        env=environment,
        input=json.dumps({"answer": answer}),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


def ledger(workspace, environment):
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    (decisions,) = (Path(common) / "aoni" / "changes").rglob("decisions.json")
    return decisions.parent


@given("the ledger holds the declaration of done in the old layout")
def declaration_in_old_layout(workspace, environment):
    directory = ledger(workspace, environment)
    (declaration,) = (directory / "declarations").iterdir()
    declaration.rename(directory / "done")
    (directory / "declarations").rmdir()


@given("the ledger holds the approval in the old layout")
def approval_in_old_layout(workspace, environment):
    directory = ledger(workspace, environment)
    (approval,) = (directory / "approvals").iterdir()
    approval.rename(directory / "approval.json")
    (directory / "approvals").rmdir()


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


@given(
    parsers.parse(
        'the pull request of the branch "{branch}" is open with a commit after the branch head that changes the tree'
    )
)
def pull_request_open_after_head_changing_tree(fake_gh, workspace, environment, branch):
    """Opens the pull request with a commit pushed from elsewhere after the branch head, whose tree is the one before it."""
    after = subprocess.run(
        ["git", "commit-tree", "HEAD~^{tree}", "-p", "HEAD", "-m", "Pushed from elsewhere"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    commits = [commit(workspace, environment), commit(workspace, environment, after)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment))])


@given(parsers.parse('the pull request of the branch "{branch}" is open against "{base}"'))
def pull_request_open_against(fake_gh, workspace, environment, branch, base):
    commits = [commit(workspace, environment, "HEAD~"), commit(workspace, environment)]
    files = changed_files(workspace, environment)
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, base=base, files=files)])


@given(
    parsers.re(r'the pull request of the branch "(?P<branch>[^"]+)" is open changing (?P<files>"[^"]+"(?: and "[^"]+")*)')
)
def pull_request_open_changing(fake_gh, workspace, environment, branch, files):
    commits = [commit(workspace, environment, "HEAD~"), commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=re.findall(r'"([^"]+)"', files))])


@given(parsers.parse('the branch "{branch}" has an open pull request and a newer one closed without merge'))
def pull_requests_open_and_newer_closed(fake_gh, workspace, environment, branch):
    """Lists the pull requests newest first, as gh pr list orders them."""
    commits = [commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "CLOSED", commits, number=2), pull_request(branch, "OPEN", commits)])


def set_mergeable(fake_gh, mergeable):
    """Makes gh give mergeable as the "mergeable" of the pull request, keeping what it answered before."""
    github = json.loads((fake_gh / "github.json").read_text())
    (pull_request,) = github["pull_requests"]
    pull_request["mergeable"] = mergeable
    (fake_gh / "github.json").write_text(json.dumps(github))


@given("the pull request conflicts with its base")
def pull_request_conflicting(fake_gh):
    set_mergeable(fake_gh, "CONFLICTING")


@given("GitHub has not yet found whether the pull request conflicts with its base")
def pull_request_mergeable_unknown(fake_gh):
    set_mergeable(fake_gh, "UNKNOWN")


@given(parsers.re(r'a review is requested on the pull request of (?P<kind>the user|the team) "(?P<name>[^"]+)"'))
def review_requested(fake_gh, kind, name):
    """Makes gh give a request for a review by the user or the team as GitHub gives it, the team by its slug."""
    github = json.loads((fake_gh / "github.json").read_text())
    (pull_request,) = github["pull_requests"]
    if kind == "the user":
        request = {"__typename": "User", "login": name}
    else:
        request = {"__typename": "Team", "name": name.split("/")[-1], "slug": name}
    pull_request["reviewRequests"].append(request)
    (fake_gh / "github.json").write_text(json.dumps(github))


@given(parsers.parse('the pull request has been opened by "{login}"'))
def pull_request_opened_by(fake_gh, login):
    """Makes gh give the user as the "author" of the pull request, as gh pr list gives it."""
    github = json.loads((fake_gh / "github.json").read_text())
    (pull_request,) = github["pull_requests"]
    pull_request["author"] = {"id": f"U_{login}", "is_bot": False, "login": login, "name": ""}
    (fake_gh / "github.json").write_text(json.dumps(github))


@given(parsers.parse('a review is requested on the pull request of the bot "{login}"'))
def review_requested_of_bot(fake_gh, login):
    """Leaves the requests gh gives as they were: gh lists no bot in "reviewRequests", as GitHub's Copilot shows."""


@given(
    parsers.re(
        r'(?P<bot>the bot )?"(?P<reviewer>[^"]+)" has (?P<review>approved|requested changes on|commented on) '
        r"(?P<revision>the branch head|the commit before the branch head) on the pull request"
        r'(?: with "(?P<body>[^"]*)")?'
    )
)
def reviewed(fake_gh, workspace, environment, bot, reviewer, review, revision, body):
    """Makes gh give the review after the others of the pull request, given on the commit, as the REST API gives it.

    A bot's login ends in "[bot]" there, and its "type" is "Bot".
    """
    state = {"approved": "APPROVED", "requested changes on": "CHANGES_REQUESTED", "commented on": "COMMENTED"}[review]
    oid = commit(workspace, environment, {"the branch head": "HEAD", "the commit before the branch head": "HEAD~"}[revision])["oid"]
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


@given(parsers.parse('the latest review of "{reviewer}" on the pull request has been dismissed'))
def review_dismissed(fake_gh, reviewer):
    """Makes gh give the latest review of the reviewer as DISMISSED, as the REST API gives a dismissed review."""
    github = json.loads((fake_gh / "github.json").read_text())
    (pull_request,) = github["pull_requests"]
    [review for review in pull_request["reviews"] if review["user"]["login"] == reviewer][-1]["state"] = "DISMISSED"
    (fake_gh / "github.json").write_text(json.dumps(github))


@given('the "gh api" command fails for the reviews')
def gh_api_reviews_fails(fake_gh):
    fail_fake_reviews(fake_gh, "HTTP 502: Bad Gateway (https://api.github.com/repos/octo/greeting/pulls/1/reviews)")


@when("the agent merges the base of the pull request into the branch")
def base_merged_in(fake_gh, workspace, environment):
    """Commits a file on the base, then merges the base into the branch, as resolving a conflict with it does."""
    (pull_request,) = json.loads((fake_gh / "github.json").read_text())["pull_requests"]
    branch = pull_request["headRefName"]
    base = pull_request["baseRefName"]
    subprocess.run(["git", "switch", "-q", base], cwd=workspace, env=environment, check=True, capture_output=True)
    (workspace / "base.txt").write_text("base\n")
    for args in (
        ["add", "--", "base.txt"],
        ["commit", "-q", "-m", "Change the base"],
        ["switch", "-q", branch],
        ["merge", "-q", "--no-edit", base],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given('the "gh" command fails')
def gh_fails(fake_gh):
    write_fake_gh(fake_gh, failure="HTTP 502: Bad Gateway (https://api.github.com/graphql)")


@given(parsers.parse('a fork\'s branch "{branch}" has a merged pull request'))
def fork_pull_request_merged(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "MERGED", commits, head="other/aoni")])


@given(parsers.parse('the branch "{branch}" has been pushed to the fork "{fork}"'))
def branch_pushed_to_fork(workspace, environment, branch, fork):
    """Leaves the repository as `git push -u fork <branch>` to github.com/<fork> leaves it, with no real remote."""
    push_branch(workspace, environment, branch, "fork", f"https://github.com/{fork}.git")


@given(parsers.parse('the branch "{branch}" has been pushed to "{url}"'))
def branch_pushed_to_url(workspace, environment, branch, url):
    """Leaves the repository as `git push -u origin <branch>` to url leaves it, with no real remote."""
    push_branch(workspace, environment, branch, "origin", url)


@given(parsers.parse('the branch "{branch}" tracks the local branch "{base}"'))
def branch_tracks_local_branch(workspace, environment, branch, base):
    """Leaves the repository as `git branch --set-upstream-to=<base> <branch>` leaves it: git names "." its remote."""
    subprocess.run(
        ["git", "branch", "-q", f"--set-upstream-to={base}", branch],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )


@given(parsers.parse('a pull request of the branch "{branch}" from the fork "{fork}" has been merged'))
def pull_request_from_fork_merged(fake_gh, workspace, environment, branch, fork):
    commits = [commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "MERGED", commits, head=fork)])


@given(parsers.parse('a pull request of the branch "{branch}" from a deleted fork has been merged'))
def pull_request_from_deleted_fork_merged(fake_gh, workspace, environment, branch):
    """Merges a pull request from a fork as gh gives it once the fork is deleted: headRepository null, no owner login."""
    deleted = pull_request(branch, "MERGED", [commit(workspace, environment)], head="agent/aoni")
    write_fake_gh(fake_gh, [{**deleted, "headRepositoryOwner": {"login": ""}, "headRepository": None}])


@given(parsers.parse('a pull request of the branch "{branch}" created a day before the branch has been merged'))
def earlier_pull_request_merged(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "MERGED", commits, created=time.time() - 24 * 60 * 60)])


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


@given(parsers.parse('a workflow "{name}" on pull requests in "{file}" committed on the branch'))
def workflow_on_pull_requests_in_file(workspace, environment, name, file):
    commit_workflow(workspace, environment, file, f"name: {name}\non:\n  pull_request:\n{WORKFLOW_JOBS}")


@given(parsers.parse('a workflow with no name on pull requests in "{file}" committed on the branch'))
def workflow_without_name(workspace, environment, file):
    commit_workflow(workspace, environment, file, f"on:\n  pull_request:\n{WORKFLOW_JOBS}")


@given(parsers.parse('a workflow "{name}" on pushes committed on the branch'))
def workflow_on_pushes(workspace, environment, name):
    commit_workflow(workspace, environment, f"{name}.yml", f"name: {name}\non:\n  push:\n{WORKFLOW_JOBS}")


@given(parsers.parse('a workflow file "{file}" committed on the branch with'))
def workflow_file(workspace, environment, file, docstring):
    commit_workflow(workspace, environment, file, f"{docstring}\n{WORKFLOW_JOBS}")


@given(parsers.parse('a workflow file "{file}" that is not YAML committed on the branch'))
def workflow_not_yaml(workspace, environment, file):
    commit_workflow(workspace, environment, file, "name: [\n")


RUN_COMMIT = r"(?P<on>the branch head|the commit before the branch head|the last commit of the pull request|a commit outside the pull request)"


def run_commit(fake_gh, workspace, environment, on):
    """Gives the sha of the commit a run is on, as gh run list gives its headSha."""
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


@given(parsers.re(rf'the workflow "(?P<workflow>[^"]+)" is running in the run (?P<number>\d+) on {RUN_COMMIT}'))
def workflow_running(fake_gh, workspace, environment, workflow, number, on):
    sha = run_commit(fake_gh, workspace, environment, on)
    add_fake_run(fake_gh, run(workspace, environment, workflow, int(number), sha, "in_progress", ""))


@given(
    parsers.re(
        rf'the workflow "(?P<workflow>[^"]+)" has concluded "(?P<conclusion>[^"]+)" in the run (?P<number>\d+) on {RUN_COMMIT}'
    )
)
def workflow_concluded(fake_gh, workspace, environment, workflow, conclusion, number, on):
    sha = run_commit(fake_gh, workspace, environment, on)
    add_fake_run(fake_gh, run(workspace, environment, workflow, int(number), sha, "completed", conclusion))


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


@given(parsers.parse("the intervals of the wait are scaled by {scale}"))
def wait_scaled(environment, scale):
    """Gives aoni the scale in AONI_WAIT_SCALE, as given, so that a wait passes without sleeping for minutes."""
    environment["AONI_WAIT_SCALE"] = scale


GO_DURATION = re.compile(r"(?<![\w.])(?:\d+(?:\.\d+)?(?:h|ms|us|µs|ns|m|s))+(?!\w)")
GO_UNITS = {"h": 3600 * 10**9, "m": 60 * 10**9, "s": 10**9, "ms": 10**6, "us": 10**3, "µs": 10**3, "ns": 1}


def nanoseconds(duration):
    """Reads a duration as Go writes it, such as "1m30s" or "2.5ms", in nanoseconds."""
    return sum(
        Decimal(amount) * GO_UNITS[unit] for amount, unit in re.findall(r"(\d+(?:\.\d+)?)(h|ms|us|µs|ns|m|s)", duration)
    )


@then(parsers.parse('stderr has {count:d} lines, each naming "{name}"'))
def stderr_lines_naming(result, count, name):
    lines = result.stderr.splitlines()
    assert len(lines) == count, result.stderr
    assert all(name in line for line in lines), result.stderr


@then(parsers.parse('stderr has {count:d} lines naming "{name}"'))
def stderr_lines_with_name(result, count, name):
    assert len([line for line in result.stderr.splitlines() if name in line]) == count, result.stderr


@then("stderr names, one line per round, an interval within these bounds times the scale:")
def stderr_names_intervals_within(result, environment, datatable):
    """Each line of stderr names one duration, as Go writes it, within the bounds of its round times AONI_WAIT_SCALE.

    The bounds stretch by a microsecond, for the rounding of an interval times a scale to nanoseconds.
    """
    scale = Decimal(environment["AONI_WAIT_SCALE"])
    lines = result.stderr.splitlines()
    assert len(lines) == len(datatable) - 1, result.stderr
    for line, (round_, least, most) in zip(lines, datatable[1:]):
        (interval,) = GO_DURATION.findall(line)
        low = nanoseconds(least) * scale - 1000
        high = nanoseconds(most) * scale + 1000
        assert low <= nanoseconds(interval) <= high, f"round {round_}: {interval} not within {least} and {most}"


@then('stdout is what "aoni next" prints')
def stdout_as_next(aoni_binary, workspace, environment, result):
    plain = subprocess.run([str(aoni_binary), "next"], cwd=workspace, env=environment, capture_output=True, text=True)
    assert result.stdout == plain.stdout


@given('the "gh run list" command fails')
def gh_run_list_fails(fake_gh):
    fail_fake_run_list(fake_gh, "HTTP 502: Bad Gateway (https://api.github.com/repos/octo/greeting/actions/runs)")


@given(parsers.parse('the "gh run list" command fails after gh has listed the runs {lists:d} times'))
def gh_run_list_fails_after(fake_gh, lists):
    fail_fake_run_list(
        fake_gh, "HTTP 502: Bad Gateway (https://api.github.com/repos/octo/greeting/actions/runs)", after=lists
    )


@when("the agent takes the last commit of the pull request into the branch")
def last_commit_taken_in(fake_gh, workspace, environment):
    """Fast-forwards the branch to the last commit of the pull request, as a pull of a commit pushed from elsewhere does."""
    (pull_request,) = json.loads((fake_gh / "github.json").read_text())["pull_requests"]
    subprocess.run(
        ["git", "merge", "-q", "--ff-only", pull_request["commits"][-1]["oid"]],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )


@given(parsers.re(r"the (?P<which>first|last) commit of the pull request was committed (?P<minutes>\d+) minutes ago"))
def pull_request_commit_aged(fake_gh, which, minutes):
    """Makes gh give the first or the last commit of the pull request as committed minutes before now."""
    github = json.loads((fake_gh / "github.json").read_text())
    (pull_request,) = github["pull_requests"]
    committed = datetime.fromtimestamp(time.time() - int(minutes) * 60, timezone.utc)
    pull_request["commits"][{"first": 0, "last": -1}[which]]["committedDate"] = committed.strftime("%Y-%m-%dT%H:%M:%SZ")
    (fake_gh / "github.json").write_text(json.dumps(github))


@then("stderr names the date of the last commit of the pull request")
def stderr_names_last_commit_date(fake_gh, result):
    (pull_request,) = json.loads((fake_gh / "github.json").read_text())["pull_requests"]
    assert pull_request["commits"][-1]["committedDate"] in result.stderr


@given('the "gh pr merge" command fails')
def gh_pr_merge_fails(fake_gh):
    fail_fake_pr_merge(fake_gh, "X Pull request octo/greeting#1 is not mergeable: the merge commit cannot be cleanly created.")


@then(parsers.parse('aoni has run "gh pr merge {arguments}" once'))
def gh_merge_ran_once(fake_gh, arguments):
    assert fake_merges(fake_gh) == [["pr", "merge", *arguments.split()]]


@then('aoni has run no "gh pr merge"')
def gh_merge_not_run(fake_gh):
    assert fake_merges(fake_gh) == []


def push_branch(workspace, environment, branch, remote, url):
    """Leaves the repository as `git push -u <remote> <branch>` to url leaves it, with no real remote.

    The remote holds the branch, and its HEAD names "master" as its default branch.
    """
    for args in (
        ["remote", "add", remote, url],
        ["update-ref", f"refs/remotes/{remote}/master", "refs/heads/master"],
        ["symbolic-ref", f"refs/remotes/{remote}/HEAD", f"refs/remotes/{remote}/master"],
        ["update-ref", f"refs/remotes/{remote}/{branch}", f"refs/heads/{branch}"],
        ["branch", "-q", f"--set-upstream-to={remote}/{branch}", branch],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


POLICY_SHAPES = {
    "": "",
    " for review": "review = true\n",
    " not for review": "review = false\n",
    " for review with an example": "review = true\nexample = '''\nfmt.Println(greeting)\n'''\n",
    " that is not TOML": "review = true\ntext = 'unclosed\n",
    " whose review is a string": 'review = "true"\n',
}


@given(
    parsers.re(
        r'a policy "(?P<policy>[^"]+)"'
        r"(?P<shape>| for review| not for review| for review with an example| that is not TOML| whose review is a string)"
    )
)
def policy(workspace, policy, shape):
    """Writes .shampoo/policies/<policy>.toml in the working tree with a text and the shape named."""
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(f"{POLICY_SHAPES[shape]}text = 'The policy {policy}.'\n")


@given(parsers.parse("the change of the branch has come to {lines:d} changed lines"))
def change_come_to_lines(workspace, environment, lines):
    """Commits "lines.txt" with as many lines as bring the change, from the commit the branch was created from, to lines.

    The lines are counted as "git diff --numstat" counts them, over every file the branch changed.
    """
    base = subprocess.run(
        ["git", "merge-base", "master", "HEAD"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    numstat = subprocess.run(
        ["git", "diff", "--numstat", base, "HEAD"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout
    changed = sum(int(added) + int(deleted) for added, deleted, _ in (line.split("\t", 2) for line in numstat.splitlines()))
    missing = lines - changed
    assert missing > 0, f"the branch has already changed {changed} lines"
    (workspace / "lines.txt").write_text("".join(f"line {number}\n" for number in range(missing)))
    for args in (
        ["add", "--", "lines.txt"],
        ["commit", "-q", "-m", "Change lines.txt"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@then('the "prompt" on stdout contains the command "git diff <from> <to>" of the "change"')
def prompt_contains_change(result):
    report = json.loads(result.stdout)
    command = f"git diff {report['change']['from']} {report['change']['to']}"
    assert command in report["prompt"], report["prompt"]


def refs_of_aoni(workspace, environment, prefix="refs/aoni/"):
    """Gives each ref under prefix with the commit it points at, as git for-each-ref lists them."""
    return subprocess.run(
        ["git", "for-each-ref", "--format=%(refname) %(objectname)", prefix],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.splitlines()


@given("the refs of aoni have been recorded", target_fixture="recorded_refs")
def refs_recorded(workspace, environment):
    recorded = refs_of_aoni(workspace, environment)
    assert recorded, "no ref of aoni to record"
    return recorded


@then("the refs of aoni are the recorded ones")
def refs_as_recorded(workspace, environment, recorded_refs):
    assert refs_of_aoni(workspace, environment) == recorded_refs


def refs_of_change(workspace, environment):
    """Lists refs/aoni/changes/<branch>/<change>/ as internal/git/keep.go names it.

    <branch> is the whole name of the branch, slashes and all, and <change> the name of the one ledger of the change.
    """
    branch = subprocess.run(
        ["git", "branch", "--show-current"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    prefix = f"refs/aoni/changes/{branch}/{ledger(workspace, environment).name}/"
    return refs_of_aoni(workspace, environment, prefix)


@given("the refs of the change have been kept")
def refs_of_change_kept(workspace, environment):
    assert refs_of_change(workspace, environment), "no ref of the change has been kept"


@then("no ref of the change is left")
def no_ref_of_change(workspace, environment):
    assert refs_of_change(workspace, environment) == []


def lock_refs_of_change(workspace, environment):
    """Holds a lock file beside each ref of the change, as a git that is writing it does, so git cannot delete it."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    locks = [Path(common) / f"{line.split()[0]}.lock" for line in refs_of_change(workspace, environment)]
    for lock in locks:
        lock.touch()
    return locks


@given("git cannot delete the refs of the change")
def refs_of_change_undeletable(workspace, environment):
    assert lock_refs_of_change(workspace, environment), "no ref of the change to lock"


@given(parsers.parse('an "aoni next" has failed to delete the refs of the change'))
def next_failed_to_delete(aoni_binary, workspace, environment):
    locks = lock_refs_of_change(workspace, environment)
    subprocess.run([str(aoni_binary), "next"], cwd=workspace, env=environment, capture_output=True, text=True)
    for lock in locks:
        lock.unlink()
    assert refs_of_change(workspace, environment), "the failed aoni next left no ref of the change"
