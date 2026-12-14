import json
import os
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import ANSWER, REPO_ROOT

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


@given("a directory that is not a git repository", target_fixture="environment")
def directory_outside_git(workspace):
    return {**os.environ, "GIT_CEILING_DIRECTORIES": str(workspace.parent)}


@when(parsers.parse('the agent runs "aoni {arguments}"'), target_fixture="result")
def run_aoni(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )


@then(parsers.parse('stdout is JSON whose "{key}" is "{value}"'))
def stdout_json_field_is(result, key, value):
    assert json.loads(result.stdout)[key] == value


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
