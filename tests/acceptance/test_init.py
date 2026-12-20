import json
import os
import subprocess
import tomllib

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "init.feature"))

HAND_WRITTEN = "text = 'Written by hand.'\n"
ACCEPTANCE = REPO_ROOT / "tests" / "acceptance"


def files_under(workspace, directory):
    """Lists the files under directory, by their paths from the root of the repository, in sorted order."""
    return sorted(path.relative_to(workspace).as_posix() for path in (workspace / directory).rglob("*") if path.is_file())


@given(parsers.parse('a policy "{policy}" written by hand'))
def policy_written_by_hand(workspace, policy):
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(HAND_WRITTEN)


@given(parsers.parse('a policy "{policy}" written by hand marked for review'))
def policy_written_by_hand_marked(workspace, policy):
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("review = true\ntext = 'Written by hand.'\n")


@given(parsers.re(r'every recommended policy(?: but "(?P<but>[^"]+)")? written by hand with (?P<review>no "review"|"review" false)$'))
def recommended_policies_written_by_hand(workspace, but, review):
    content = {'no "review"': HAND_WRITTEN, '"review" false': "review = false\n" + HAND_WRITTEN}[review]
    recommended = tomllib.loads((ACCEPTANCE / "recommended_policies.toml").read_text())
    directory = workspace / ".shampoo" / "policies"
    directory.mkdir(parents=True, exist_ok=True)
    for policy in recommended:
        if policy != but:
            (directory / f"{policy}.toml").write_text(content)


@given(parsers.re(r'a policy "(?P<policy>[^"]+)" (?P<shape>that is not TOML|whose review is a string)$'))
def policy_not_taken(workspace, policy, shape):
    content = {"that is not TOML": "text = 'unclosed\n", "whose review is a string": "review = \"true\"\ntext = 'Written by hand.'\n"}[shape]
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content)


@given(parsers.parse('a rule "{rule}" written by hand'))
def rule_written_by_hand(workspace, rule):
    path = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(HAND_WRITTEN)


@given(parsers.parse('a check "{check}" written by hand'))
def check_written_by_hand(workspace, check):
    path = workspace / ".shampoo" / "checks" / f"{check}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(HAND_WRITTEN)


@given(parsers.parse('a script "{script}" that writes {lines:d} lines to "{path}"'))
def script_writing_lines(workspace, script, lines, path):
    written = "".join(f"exception {line}\\n" for line in range(lines))
    (workspace / script).write_text(f"mkdir -p '{os.path.dirname(path)}'\nprintf '{written}' > '{path}'\n")


@given(parsers.parse('"aoni {arguments}" has been run with the input {given}'))
def aoni_run_with_input(aoni_binary, workspace, environment, arguments, given):
    subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=given,
        check=True,
        capture_output=True,
        text=True,
    )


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


@when(parsers.parse('the agent runs "aoni {arguments}" with the checks shampoo\'s init was given in "{fixture}"'), target_fixture="result")
def run_aoni_with_shampoo_input(aoni_binary, workspace, environment, arguments, fixture):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=(ACCEPTANCE / fixture / "input.json").read_text(),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with the checks shampoo\'s init was given in "{fixture}" as "{given}"'), target_fixture="result")
def run_aoni_with_shampoo_input_file(aoni_binary, workspace, environment, arguments, fixture, given):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=(ACCEPTANCE / fixture / given).read_text(),
        capture_output=True,
        text=True,
    )


@then(parsers.parse('the files under "{directory}" are'))
def files_under_are(workspace, directory, docstring):
    assert files_under(workspace, directory) == sorted(docstring.split()), files_under(workspace, directory)


@then(parsers.parse('every policy under "{directory}" holds shampoo\'s recommended text and is marked for review'))
def every_policy_is_recommended(workspace, directory):
    recommended = tomllib.loads((REPO_ROOT / "tests" / "acceptance" / "recommended_policies.toml").read_text())
    written = {path.stem: tomllib.loads(path.read_text()) for path in (workspace / directory).glob("*.toml")}
    assert sorted(written) == sorted(recommended), sorted(written)
    for policy, expected in recommended.items():
        assert written[policy] == {"text": expected["text"], "review": True}, f"{policy}: {written[policy]!r}"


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


@then(parsers.parse('stdout is JSON whose "{key}" lists the files under "{directory}"'))
def json_list_lists_files(workspace, result, key, directory):
    assert sorted(json.loads(result.stdout)[key]) == files_under(workspace, directory), result.stdout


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


@then(parsers.parse('the rules and checks under "{directory}" are byte for byte the ones shampoo\'s init wrote in "{fixture}"'))
def rules_and_checks_are_shampoos(workspace, directory, fixture):
    for kind in ("rules", "checks"):
        expected = {path.name: path.read_bytes() for path in (ACCEPTANCE / fixture / kind).glob("*.toml")}
        written = {path.name: path.read_bytes() for path in (workspace / directory / kind).glob("*.toml")}
        assert sorted(written) == sorted(expected), f"{kind}: {sorted(written)}"
        for name, data in expected.items():
            assert written[name] == data, f"{kind}/{name}: {written[name]!r}"


@then(parsers.parse('the rule "{rule}" is the one written by hand'))
def rule_is_hand_written(workspace, rule):
    assert (workspace / ".shampoo" / "rules" / f"{rule}.toml").read_text() == HAND_WRITTEN


@then(parsers.parse('the check "{check}" is the one written by hand'))
def check_is_hand_written(workspace, check):
    assert (workspace / ".shampoo" / "checks" / f"{check}.toml").read_text() == HAND_WRITTEN


@then("nothing is written in the repository")
def nothing_written_in_repository(workspace, environment):
    status = subprocess.run(
        ["git", "status", "--porcelain", "--untracked-files=all", "--ignored"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout
    assert status == "", status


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


@then("the settings file is the one committed on the branch")
def settings_file_is_committed(workspace, environment):
    committed = subprocess.run(
        ["git", "show", "HEAD:.shampoo/settings.toml"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout
    assert (workspace / ".shampoo" / "settings.toml").read_text() == committed


@then(parsers.parse("the settings file holds the views {views} alone"))
def settings_file_holds_views(workspace, views):
    settings = tomllib.loads((workspace / ".shampoo" / "settings.toml").read_text())
    assert settings == {"state-machine": {"human-review": {"views": json.loads(views)}}}, settings
