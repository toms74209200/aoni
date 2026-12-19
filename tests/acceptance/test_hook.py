import json
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "hook.feature"))

STOP_FOLLOWING_A_BLOCKED_ONE = {"hook_event_name": "Stop", "stop_hook_active": True}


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
