import json
import os
import subprocess
import tomllib

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "init.feature"))

HAND_WRITTEN = "text = 'Written by hand.'\n"


def files_under(workspace, directory):
    """Lists the files under directory, by their paths from the root of the repository, in sorted order."""
    return sorted(path.relative_to(workspace).as_posix() for path in (workspace / directory).rglob("*") if path.is_file())


@given(parsers.parse('a policy "{policy}" written by hand'))
def policy_written_by_hand(workspace, policy):
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(HAND_WRITTEN)


@given("a directory that is not a git repository", target_fixture="environment")
def directory_outside_git(workspace):
    return {**os.environ, "GIT_CEILING_DIRECTORIES": str(workspace.parent)}


@when(parsers.parse('the agent runs "aoni {arguments}" with no input from the directory "{directory}"'), target_fixture="result")
def run_aoni_from_directory(aoni_binary, workspace, environment, arguments, directory):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace / directory,
        env=environment,
        input="",
        capture_output=True,
        text=True,
    )


@then(parsers.parse('the files under "{directory}" are'))
def files_under_are(workspace, directory, docstring):
    assert files_under(workspace, directory) == sorted(docstring.split()), files_under(workspace, directory)


@then("stderr is empty")
def stderr_is_empty(result):
    assert result.stderr == "", result.stderr


@then(parsers.parse('every policy under "{directory}" has a text and is marked for review'))
def every_policy_for_review(workspace, directory):
    paths = sorted((workspace / directory).glob("*.toml"))
    assert paths, f"no policy under {directory}"
    for path in paths:
        policy = tomllib.loads(path.read_text())
        assert set(policy) == {"text", "review"}, f"{path.name}: {policy!r}"
        assert isinstance(policy["text"], str) and policy["text"].strip(), f"{path.name}: {policy!r}"
        assert policy["review"] is True, f"{path.name}: {policy!r}"


@then(parsers.parse('"aoni policies" prints every policy under "{directory}"'))
def policies_prints_every_policy(aoni_binary, workspace, environment, directory):
    printed = subprocess.run(
        [str(aoni_binary), "policies"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert printed.returncode == 0, printed.stderr
    paths = sorted((workspace / directory).glob("*.toml"))
    assert paths, f"no policy under {directory}"
    for path in paths:
        assert f"## {path.stem}" in printed.stdout.splitlines(), printed.stdout
        assert tomllib.loads(path.read_text())["text"] in printed.stdout, printed.stdout


@then(parsers.parse('stdout is JSON whose "written" lists the files under "{directory}"'))
def written_lists_files(workspace, result, directory):
    assert sorted(json.loads(result.stdout)["written"]) == files_under(workspace, directory), result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" is empty'))
def json_list_is_empty(result, key):
    assert json.loads(result.stdout)[key] == [], result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" is "{path}" alone'))
def json_list_is_alone(result, key, path):
    assert json.loads(result.stdout)[key] == [path], result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" has "{path}"'))
def json_list_has(result, key, path):
    assert path in json.loads(result.stdout)[key], result.stdout


@then(parsers.parse('the policy "{policy}" is the one written by hand'))
def policy_is_hand_written(workspace, policy):
    assert (workspace / ".shampoo" / "policies" / f"{policy}.toml").read_text() == HAND_WRITTEN


@then(parsers.parse('nothing is written outside "{directory}"'))
def nothing_outside(workspace, environment, directory):
    status = subprocess.run(
        ["git", "status", "--porcelain", "--untracked-files=all"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout
    outside = [line[3:] for line in status.splitlines() if not line[3:].startswith(directory)]
    assert outside == [], outside


@then("nothing is written in the directory")
def nothing_written_in_directory(workspace):
    written = [path.relative_to(workspace).as_posix() for path in workspace.rglob("*")]
    assert written == [], written


@then(parsers.parse('the file "{path}" exists'))
def file_exists(workspace, path):
    assert (workspace / path).is_file(), path


@then(parsers.parse('the file "{path}" does not exist'))
def file_does_not_exist(workspace, path):
    assert not (workspace / path).exists(), path


@then(parsers.parse('the line of stdout that names "{name}" contains "{text}"'))
def line_naming_contains(result, name, text):
    lines = [line for line in result.stdout.splitlines() if name in line]
    assert lines, result.stdout
    assert any(text in line for line in lines), lines
