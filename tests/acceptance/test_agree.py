import json
import subprocess

from pytest_bdd import parsers, scenarios, then, when

from conftest import AGREED_DECISIONS, REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "agree.feature"))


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
