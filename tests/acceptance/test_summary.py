import json
import subprocess

from pytest_bdd import given, parsers, scenarios, then

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "summary.feature"))

IMO_REPLY = {
    "stance": "push-back",
    "grounds": "The scope agreed in Scoping greets with the name given as the first argument, which this line does",
    "severity": "imo",
}


def run_aoni(aoni_binary, workspace, environment, arguments, stdin):
    return subprocess.run(
        [str(aoni_binary), *arguments],
        cwd=workspace,
        env=environment,
        input=stdin,
        capture_output=True,
        text=True,
    )


@given(parsers.parse("the agent's reply to thread {thread:d} that reads it as imo has been recorded"))
def reply_reading_imo_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(IMO_REPLY))
    assert result.returncode == 0, result.stderr


@then(parsers.parse('"aoni next" gives the same "{key}" again'))
def next_gives_same_again(aoni_binary, workspace, environment, result, key):
    again = run_aoni(aoni_binary, workspace, environment, ["next"], None)
    assert again.returncode == 0, again.stderr
    first = json.loads(result.stdout)[key]
    assert first, result.stdout
    assert json.loads(again.stdout)[key] == first, again.stdout
