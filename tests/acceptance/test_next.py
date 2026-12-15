import json
import os
import re
import subprocess
import time
from datetime import datetime, timezone
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import ANSWER, REPO_ROOT, add_fake_run, fail_fake_pr_merge, fail_fake_run_list, fake_merges, write_fake_gh

scenarios(str(REPO_ROOT / "features" / "next.feature"))

UPSTREAM = "owner/aoni"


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


@given("a directory that is not a git repository", target_fixture="environment")
def directory_outside_git(workspace):
    return {**os.environ, "GIT_CEILING_DIRECTORIES": str(workspace.parent)}


@then(parsers.parse('stdout is JSON whose "{key}" is "{value}"'))
def stdout_json_field_is(result, key, value):
    assert json.loads(result.stdout)[key] == value


@then(parsers.parse('stdout is JSON whose "{key}" is'))
def stdout_json_field_is_document(result, key, docstring):
    assert json.loads(result.stdout)[key] == json.loads(docstring)


@given("every reflog entry has expired")
def reflog_expired(workspace, environment):
    subprocess.run(
        ["git", "reflog", "expire", "--expire=now", "--all"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )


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


@given(parsers.parse('the pull request of the branch "{branch}" has been merged'))
def pull_request_merged(fake_gh, workspace, environment, branch):
    write_fake_gh(fake_gh, [pull_request(branch, "MERGED", [commit(workspace, environment)])])


@given(parsers.parse('the pull request of the branch "{branch}" is open'))
def pull_request_open(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment, "HEAD~"), commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment))])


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


@given(parsers.parse('the pull request of the branch "{branch}" is open with the commit before the branch head as its last'))
def pull_request_open_before_head(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment, "HEAD~")]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment, "HEAD~"))])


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


@given(parsers.parse('the branch "{branch}" has no pull request'))
def no_pull_request(fake_gh, branch):
    write_fake_gh(fake_gh, [])


@given(parsers.parse('the branch "{branch}" has an open pull request and a newer one closed without merge'))
def pull_requests_open_and_newer_closed(fake_gh, workspace, environment, branch):
    """Lists the pull requests newest first, as gh pr list orders them."""
    commits = [commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "CLOSED", commits, number=2), pull_request(branch, "OPEN", commits)])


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


@given('the "gh run list" command fails')
def gh_run_list_fails(fake_gh):
    fail_fake_run_list(fake_gh, "HTTP 502: Bad Gateway (https://api.github.com/repos/octo/greeting/actions/runs)")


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


@given("the settings file changed in the working tree with")
def settings_file_changed(workspace, docstring):
    """Writes docstring as .shampoo/settings.toml in the working tree, leaving it uncommitted."""
    (workspace / ".shampoo" / "settings.toml").write_text(f"{docstring}\n")


@given("the settings file deleted from the working tree")
def settings_file_deleted(workspace):
    """Deletes .shampoo/settings.toml from the working tree, leaving it at the branch head."""
    (workspace / ".shampoo" / "settings.toml").unlink()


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


def pull_request(branch, state, commits, head=UPSTREAM, created=None, base="master", files=(), number=1):
    """Makes the pull request number of branch with commits, oldest first, to base of UPSTREAM from the repository head.

    head is given as "<owner>/<name>". It is created now unless created gives the time in seconds. files are the
    paths it changes, as gh gives them.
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
    }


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


@then(parsers.parse('stdout is JSON without "{key}"'))
def stdout_json_without(result, key):
    assert key not in json.loads(result.stdout), result.stdout


def tree_of(workspace, environment, revision):
    return subprocess.run(
        ["git", "rev-parse", f"{revision}^{{tree}}"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()


@then(parsers.parse('the "change" on stdout runs from the tree of the commit "{subject}"'))
def change_runs_from(workspace, environment, result, subject):
    commit = subprocess.run(
        ["git", "log", "--all", "-1", "--format=%H", f"--grep=^{subject}$"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    assert json.loads(result.stdout)["change"]["from"] == tree_of(workspace, environment, commit)


@then('the "change" on stdout runs to the tree of the branch head')
def change_runs_to_head(workspace, environment, result):
    assert json.loads(result.stdout)["change"]["to"] == tree_of(workspace, environment, "HEAD")


@then(parsers.parse('the "prompt" on stdout contains "{text}"'))
def prompt_contains(result, text):
    prompt = json.loads(result.stdout)["prompt"]
    assert text in prompt, prompt


@then(parsers.parse('the "prompt" on stdout does not contain "{text}"'))
def prompt_does_not_contain(result, text):
    prompt = json.loads(result.stdout)["prompt"]
    assert text not in prompt, prompt


@then('the "prompt" on stdout contains the command "git diff <from> <to>" of the "change"')
def prompt_contains_change(result):
    report = json.loads(result.stdout)
    command = f"git diff {report['change']['from']} {report['change']['to']}"
    assert command in report["prompt"], report["prompt"]
