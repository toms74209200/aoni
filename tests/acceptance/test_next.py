import json
import os
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "next.feature"))

AGREED_DECISIONS = {
    "scope": "Greet the user by name",
    "done_when": ["aoni greets the user by the name given as its first argument"],
    "approach": "Read the name from the first argument and print the greeting",
    "commit_plan": [":sparkles: Add the greeting by name"],
}


@given(parsers.parse('a git repository on the branch "{branch}"'), target_fixture="environment")
def git_repository_on_branch(workspace, branch):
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


@when(parsers.parse('the agent runs "aoni {arguments}"'), target_fixture="result")
def run_aoni(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )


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


@when(parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions'), target_fixture="result")
def run_aoni_with_decisions(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(AGREED_DECISIONS),
        capture_output=True,
        text=True,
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


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions but no {key}'),
    target_fixture="result",
)
def run_aoni_without_decision(aoni_binary, workspace, environment, arguments, key):
    decisions = {name: value for name, value in AGREED_DECISIONS.items() if name != key}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions but an empty {key}'),
    target_fixture="result",
)
def run_aoni_with_empty_decision(aoni_binary, workspace, environment, arguments, key):
    decisions = {**AGREED_DECISIONS, key: type(AGREED_DECISIONS[key])()}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )


@then(parsers.parse("the exit code is {code:d}"))
def exit_code_is(result, code):
    assert result.returncode == code, result.stderr


@then(parsers.parse('stdout is JSON whose "{key}" is "{value}"'))
def stdout_json_field_is(result, key, value):
    assert json.loads(result.stdout)[key] == value


@then("stdout is empty")
def stdout_is_empty(result):
    assert result.stdout == ""


@then("stderr is not empty")
def stderr_is_not_empty(result):
    assert result.stderr != ""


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
