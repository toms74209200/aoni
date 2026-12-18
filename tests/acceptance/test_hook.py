import json
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT, changed_files, commit, pull_request, write_fake_gh

scenarios(str(REPO_ROOT / "features" / "hook.feature"))

TASK_FAILURE_JUDGE = '{ exit = { 1 = "task-failure", other = "workflow-failure" } }'

STOP_FOLLOWING_A_BLOCKED_ONE = {"hook_event_name": "Stop", "stop_hook_active": True}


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


@given(parsers.re(r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task) with check "(?P<check>[^"]+)"'))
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
        r" and (?P<counts>(?:budget|stop) = .+)"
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


@given(parsers.re(r"the stop has been sent back by aoni hook task (?P<count>\d+) times?"))
def stop_sent_back(aoni_binary, workspace, environment, count):
    for _ in range(int(count)):
        result = subprocess.run(
            [str(aoni_binary), "hook", "task"],
            cwd=workspace,
            env=environment,
            capture_output=True,
            text=True,
        )
        assert result.returncode == 0, result.stderr
        assert json.loads(result.stdout)["decision"] == "block", result.stdout


@given("the edit checks have failed")
def edit_checks_failed(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "guard", "edit"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 1, result.stderr


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the input of a stop following a blocked one'),
    target_fixture="result",
)
def run_aoni_with_stop_input(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(STOP_FOLLOWING_A_BLOCKED_ONE),
        capture_output=True,
        text=True,
    )


@then(parsers.parse('stdout is JSON whose "{key}" is {value:d}'))
def stdout_json_field_is_number(result, key, value):
    assert json.loads(result.stdout)[key] == value, result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" is its "{other}"'))
def stdout_json_field_is_other_field(result, key, other):
    answer = json.loads(result.stdout)
    assert answer[key] == answer[other], result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" contains "{text}"'))
def stdout_json_field_contains(result, key, text):
    assert text in json.loads(result.stdout)[key], result.stdout


@then(parsers.parse('the check "{name}" has not run'))
def check_has_not_run(workspace, name):
    record = workspace / ".git" / "checks-ran"
    assert name not in (record.read_text().split() if record.exists() else [])


@given(parsers.parse('the pull request of the branch "{branch}" is open'))
def pull_request_open(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment, "HEAD~"), commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment))])
