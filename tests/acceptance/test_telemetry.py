import json
import re
import shlex
import subprocess
from datetime import datetime, timedelta, timezone
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "telemetry.feature"))

SQLITE_HEADER = b"SQLite format 3\0"


def telemetry_records(result):
    """Gives the records of the runs of the checks on stdout, JSON Lines whose every line is one object and ends with a line break."""
    assert result.stdout == "" or result.stdout.endswith("\n"), result.stdout
    records = [json.loads(line) for line in result.stdout.splitlines()]
    assert all(isinstance(record, dict) for record in records), result.stdout
    return [record for record in records if record["type"] == "check-run"]


def telemetry_record(result, index):
    """Gives the record index of the runs of the checks on stdout, counted from 1."""
    return telemetry_records(result)[index - 1]


@given(parsers.parse('the agent has run "aoni {arguments}"'), target_fixture="ran")
def aoni_has_run(aoni_binary, workspace, environment, arguments):
    """Runs aoni with no input, whatever it exits with, and gives the times just before and just after the run."""
    before = datetime.now(timezone.utc)
    subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input="",
        capture_output=True,
        text=True,
    )
    return before, datetime.now(timezone.utc)


@given(parsers.parse('the agent has run "git {arguments}"'))
def git_has_run(workspace, environment, arguments):
    subprocess.run(
        ["git", *shlex.split(arguments)], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    )


@given('what "aoni telemetry" prints has been noted', target_fixture="noted")
def telemetry_noted(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "telemetry"], cwd=workspace, env=environment, capture_output=True, text=True
    )
    assert result.returncode == 0, result.stderr
    assert result.stdout != ""
    return result.stdout


@given("the telemetry can no longer be read or written")
def telemetry_broken(workspace, environment):
    """Puts a directory in place of the one SQLite database under the git common directory, found by its header, not its name."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    files = [path for path in Path(common).rglob("*") if path.is_file()]
    (database,) = [path for path in files if path.read_bytes().startswith(SQLITE_HEADER)]
    for path in database.parent.glob(f"{database.name}*"):
        path.unlink()
    database.mkdir()


@when('the agent runs "aoni telemetry" in another worktree', target_fixture="result")
def telemetry_in_another_worktree(aoni_binary, workspace, environment):
    worktree = workspace.parent / "worktree"
    subprocess.run(
        ["git", "worktree", "add", "-q", "-b", "add-farewell", str(worktree), "master"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )
    return subprocess.run(
        [str(aoni_binary), "telemetry"], cwd=worktree, env=environment, capture_output=True, text=True
    )


@then(parsers.re(r"stdout holds (?P<count>\d+) telemetry records?"), converters={"count": int})
def stdout_holds_records(result, count):
    assert len(telemetry_records(result)) == count, result.stdout


@then("stdout starts with what was noted")
def stdout_starts_with_noted(result, noted):
    assert result.stdout.startswith(noted), result.stdout


@then(
    parsers.re(
        r'the telemetry record (?P<index>\d+) has the keys (?P<keys>"[^"]+"(?:, "[^"]+")* and "[^"]+") alone'
    ),
    converters={"index": int},
)
def record_has_keys_alone(result, index, keys):
    record = telemetry_record(result, index)
    assert sorted(record) == sorted(re.findall(r'"([^"]+)"', keys)), record


@then(parsers.parse('the telemetry record {index:d} is of the type "{kind}"'))
def record_is_of_type(result, index, kind):
    record = telemetry_record(result, index)
    assert record["type"] == kind, record


@then(parsers.parse('the telemetry record {index:d} names a change of the branch "{branch}"'))
def record_names_change(result, index, branch):
    record = telemetry_record(result, index)
    assert sorted(record["change"]) == ["branch", "id"], record
    assert record["change"]["branch"] == branch, record
    assert isinstance(record["change"]["id"], str) and record["change"]["id"], record


@then(parsers.parse('the telemetry record {index:d} names the change of the refs of aoni on the branch "{branch}"'))
def record_names_change_of_refs(workspace, environment, result, index, branch):
    """Reads <change> from refs/aoni/changes/<branch>/<change>/, whose refs are of one change."""
    prefix = f"refs/aoni/changes/{branch}/"
    refs = subprocess.run(
        ["git", "for-each-ref", "--format=%(refname)", prefix],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.split()
    (change,) = {ref.removeprefix(prefix).split("/")[0] for ref in refs}
    assert telemetry_record(result, index)["change"] == {"branch": branch, "id": change}, result.stdout


@then(parsers.parse('the telemetry record {index:d} is of the check "{check}" at "{transition}"'))
def record_is_of_check(result, index, check, transition):
    record = telemetry_record(result, index)
    assert (record["check"], record["transition"]) == (check, transition), record


@then(parsers.parse("the telemetry record {index:d} has the outcome {outcome}"))
def record_has_outcome(result, index, outcome):
    record = telemetry_record(result, index)
    assert record["outcome"] == json.loads(outcome), record


@then(parsers.parse("the telemetry record {index:d} started while the agent ran the guard"))
def record_started_during_run(result, index, ran):
    """A time to the millisecond may fall up to a millisecond before the time it was taken at."""
    record = telemetry_record(result, index)
    before, after = ran
    assert re.fullmatch(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z", record["started-at"]), record
    started = datetime.fromisoformat(record["started-at"])
    assert before - timedelta(milliseconds=1) <= started <= after, (before, record, after)


@then(
    parsers.parse(
        "the telemetry record {index:d} took at least {least:d} milliseconds and no longer than the guard"
    )
)
def record_took(result, index, least, ran):
    record = telemetry_record(result, index)
    before, after = ran
    assert isinstance(record["duration-ms"], int), record
    assert least <= record["duration-ms"] <= (after - before) / timedelta(milliseconds=1), (before, record, after)


@then(parsers.parse("the telemetry records {first:d} and {second:d} have different ids"))
def records_have_different_ids(result, first, second):
    ids = [telemetry_record(result, index)["id"] for index in (first, second)]
    assert all(isinstance(record_id, str) and record_id for record_id in ids), ids
    assert ids[0] != ids[1], ids


@then(parsers.parse("the telemetry records {first:d} and {second:d} name the same change"))
def records_name_same_change(result, first, second):
    changes = [telemetry_record(result, index)["change"] for index in (first, second)]
    assert changes[0] == changes[1], changes


@then(parsers.parse("the telemetry records {first:d} and {second:d} name different changes"))
def records_name_different_changes(result, first, second):
    changes = [telemetry_record(result, index)["change"] for index in (first, second)]
    assert changes[0]["id"] != changes[1]["id"], changes
