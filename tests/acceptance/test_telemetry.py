import json
import re
import shlex
import subprocess
from datetime import datetime, timedelta, timezone
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT, creation

scenarios(str(REPO_ROOT / "features" / "telemetry.feature"))

SQLITE_HEADER = b"SQLite format 3\0"


RECORD_TYPES = {"telemetry": "check-run", "state-entry": "state-entry"}

KIND = r"(?P<kind>telemetry|state-entry)"


def printed_records(result):
    """Gives every record on stdout, JSON Lines whose every line is one object and ends with a line break."""
    assert result.stdout == "" or result.stdout.endswith("\n"), result.stdout
    records = [json.loads(line) for line in result.stdout.splitlines()]
    assert all(isinstance(record, dict) for record in records), result.stdout
    return records


def telemetry_records(result, kind="telemetry"):
    """Gives the records on stdout that the scenarios call a "<kind> record"."""
    return [record for record in printed_records(result) if record["type"] == RECORD_TYPES[kind]]


def telemetry_record(result, index, kind="telemetry"):
    """Gives the "<kind> record" index on stdout, counted from 1 among the records of that kind."""
    return telemetry_records(result, kind)[index - 1]


def time_of(record, key):
    """Gives a time of the record, which is in UTC, as RFC 3339 writes it, and to the millisecond."""
    assert re.fullmatch(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z", record[key]), record
    return datetime.fromisoformat(record[key])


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


@given(parsers.parse('what "aoni {arguments}" prints has been noted'), target_fixture="noted")
def stdout_noted(aoni_binary, workspace, environment, arguments):
    result = subprocess.run(
        [str(aoni_binary), *arguments.split()], cwd=workspace, env=environment, capture_output=True, text=True
    )
    assert result.returncode == 0, result.stderr
    assert result.stdout != ""
    return result.stdout


def telemetry_files(workspace, environment):
    """Gives the path of the one SQLite database under the git common directory and its files, found by its header, not its name."""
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
    return database, list(database.parent.glob(f"{database.name}*"))


@given("the telemetry can no longer be read or written", target_fixture="kept_telemetry")
def telemetry_broken(workspace, environment):
    """Puts a directory in place of the database of the telemetry, and gives the contents of its files by their paths."""
    database, files = telemetry_files(workspace, environment)
    kept = {path: path.read_bytes() for path in files}
    for path in files:
        path.unlink()
    database.mkdir()
    return kept


@given("the telemetry can be read and written again")
def telemetry_repaired(kept_telemetry):
    """Puts the files of the telemetry back as they were in place of the directory."""
    min(kept_telemetry, key=lambda path: len(path.name)).rmdir()
    for path, content in kept_telemetry.items():
        path.write_bytes(content)


@given("the telemetry has been lost")
def telemetry_lost(workspace, environment):
    """Deletes the files of the telemetry, leaving the ledger as it is."""
    _, files = telemetry_files(workspace, environment)
    for path in files:
        path.unlink()


@given(
    parsers.parse(
        'the branch head has left the reviewed tree and come back {trips:d} times, with "aoni next" run {times:d} times '
        "at the same time in each of two worktrees after each move"
    )
)
def next_run_at_the_same_time(aoni_binary, workspace, environment, trips, times):
    """Starts every run of a move before waiting for any, half of them in a second worktree of the same branch."""
    worktree = workspace.parent / "worktree"
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    subprocess.run(
        ["git", "worktree", "add", "-q", "--force", str(worktree), branch],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
    )
    leave = ["commit", "-q", "-a", "-m", "Change greeting again"]
    come_back = ["reset", "-q", "--hard", "HEAD~"]
    for move in [leave, come_back] * trips:
        (workspace / "greeting").write_text("third\n")
        subprocess.run(["git", *move], cwd=workspace, env=environment, check=True, capture_output=True)
        started = [
            subprocess.Popen(
                [str(aoni_binary), "next"],
                cwd=directory,
                env=environment,
                stdin=subprocess.DEVNULL,
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                text=True,
            )
            for _ in range(times)
            for directory in (workspace, worktree)
        ]
        ended = [(process.communicate(timeout=60)[1], process.returncode) for process in started]
        assert ended == [("", 0)] * len(started), ended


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


@then(parsers.re(rf"stdout holds (?P<count>\d+) {KIND} records?"), converters={"count": int})
def stdout_holds_records(result, count, kind):
    assert len(telemetry_records(result, kind)) == count, result.stdout


@then("stdout starts with what was noted")
def stdout_starts_with_noted(result, noted):
    assert result.stdout.startswith(noted), result.stdout


@then("stdout is what was noted")
def stdout_is_noted(result, noted):
    assert result.stdout == noted, result.stdout


@then(
    parsers.re(
        rf'the {KIND} record (?P<index>\d+) has the keys (?P<keys>"[^"]+"(?:, "[^"]+")* and "[^"]+") alone'
    ),
    converters={"index": int},
)
def record_has_keys_alone(result, kind, index, keys):
    record = telemetry_record(result, index, kind)
    assert sorted(record) == sorted(re.findall(r'"([^"]+)"', keys)), record


@then(parsers.parse('the telemetry record {index:d} is of the type "{kind}"'))
def record_is_of_type(result, index, kind):
    record = telemetry_record(result, index)
    assert record["type"] == kind, record


@then(
    parsers.re(rf'the {KIND} record (?P<index>\d+) names a change of the branch "(?P<branch>[^"]+)"'),
    converters={"index": int},
)
def record_names_change(result, kind, index, branch):
    record = telemetry_record(result, index, kind)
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
    started = time_of(record, "started-at")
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


@then(
    parsers.re(rf"the {KIND} records (?P<first>\d+) and (?P<second>\d+) have different ids"),
    converters={"first": int, "second": int},
)
def records_have_different_ids(result, kind, first, second):
    ids = [telemetry_record(result, index, kind)["id"] for index in (first, second)]
    assert all(isinstance(record_id, str) and record_id for record_id in ids), ids
    assert ids[0] != ids[1], ids


@then(
    parsers.re(rf"the {KIND} records (?P<first>\d+) and (?P<second>\d+) name the same change"),
    converters={"first": int, "second": int},
)
def records_name_same_change(result, kind, first, second):
    changes = [telemetry_record(result, index, kind)["change"] for index in (first, second)]
    assert changes[0] == changes[1], changes


@then(
    parsers.re(rf"the {KIND} records (?P<first>\d+) and (?P<second>\d+) name different changes"),
    converters={"first": int, "second": int},
)
def records_name_different_changes(result, kind, first, second):
    changes = [telemetry_record(result, index, kind)["change"] for index in (first, second)]
    assert changes[0]["id"] != changes[1]["id"], changes


NAMES = r'(?P<names>"[^"]+"(?:, "[^"]+")*(?: and "[^"]+")?)'


@then(parsers.re(rf"the states recorded are {NAMES}"))
def states_recorded(result, names):
    states = [record["state"] for record in telemetry_records(result, "state-entry")]
    assert states == re.findall(r'"([^"]+)"', names), result.stdout


@then(parsers.re(rf"stdout holds the records {NAMES} in this order"))
def stdout_holds_types(result, names):
    assert [record["type"] for record in printed_records(result)] == re.findall(r'"([^"]+)"', names), result.stdout


@then("every record on stdout names the same change")
def records_all_name_same_change(result):
    changes = [record["change"] for record in printed_records(result)]
    assert changes and all(change == changes[0] for change in changes), changes


@then(parsers.parse("the state-entry record {index:d} was seen while the agent ran the command"))
def state_seen_during_run(result, index, ran):
    """A time to the millisecond may fall up to a millisecond before the time it was taken at."""
    record = telemetry_record(result, index, "state-entry")
    before, after = ran
    assert before - timedelta(milliseconds=1) <= time_of(record, "seen-at") <= after, (before, record, after)


@then(
    parsers.parse(
        "the state-entry record {index:d} was seen at least {least:d} milliseconds after the agent started the command"
    )
)
def state_seen_after(result, index, least, ran):
    record = telemetry_record(result, index, "state-entry")
    before, _ = ran
    assert time_of(record, "seen-at") >= before + timedelta(milliseconds=least - 1), (before, record)


@then(parsers.parse("the state-entry record {index:d} was entered when it was seen"))
def state_entered_when_seen(result, index):
    record = telemetry_record(result, index, "state-entry")
    assert time_of(record, "entered-at") == time_of(record, "seen-at"), record


@then("every state-entry record after the first was entered when it was seen")
def states_after_first_entered_when_seen(result):
    records = telemetry_records(result, "state-entry")[1:]
    assert records, result.stdout
    for record in records:
        assert time_of(record, "entered-at") == time_of(record, "seen-at"), record


@then(parsers.parse('the state-entry record {index:d} was entered when the branch "{branch}" was created'))
def state_entered_at_creation(workspace, environment, result, index, branch):
    created, _ = creation(workspace, environment, branch)
    record = telemetry_record(result, index, "state-entry")
    assert time_of(record, "entered-at") == datetime.fromtimestamp(int(created.split()[0]), timezone.utc), record


@then(parsers.parse("the state-entry record {index:d} tells no time of entry"))
def state_tells_no_entry(result, index):
    record = telemetry_record(result, index, "state-entry")
    assert "entered-at" not in record, record


@then("no two state-entry records in a row name the same state")
def states_in_a_row_differ(result):
    states = [record["state"] for record in telemetry_records(result, "state-entry")]
    assert all(former != latter for former, latter in zip(states, states[1:])), states
