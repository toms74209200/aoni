import hashlib
import json
import re
import shlex
import subprocess
from datetime import datetime, timedelta, timezone
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import (
    FINDINGS,
    REPO_ROOT,
    SESSION,
    USAGE,
    build_release,
    creation,
    fake_calls,
    mark_for_review,
    message,
    must_of_the_round,
    run_review,
    run_with_input,
    stop_input,
    subagents_path,
    transcript_path,
    update_pull_request,
)

scenarios(str(REPO_ROOT / "features" / "telemetry.feature"))

SQLITE_HEADER = b"SQLite format 3\0"


RECORD_TYPES = {
    "telemetry": "check-run",
    "state-entry": "state-entry",
    "token-usage": "token-usage",
    "agent-review": "agent-review",
    "finding-settlement": "finding-settlement",
    "finding-dispute": "finding-dispute",
    "thread-entry": "thread-entry",
    "workflow-run": "workflow-run",
    "change-merge": "change-merge",
    "process-version": "process-version",
}

KIND = r"(?P<kind>telemetry|state-entry|token-usage|agent-review|finding-settlement|finding-dispute|thread-entry|workflow-run|change-merge|process-version)"

COUNTS = USAGE.replace("?P<", "?P<of_")

TOKEN_RECORD_OF = f"the token-usage record of {COUNTS}"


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


@given(parsers.parse('the agent has run "aoni {arguments}" with the transcript'), target_fixture="ran")
def aoni_has_run_with_transcript(aoni_binary, workspace, environment, arguments):
    """Runs aoni with the input of a stop, whatever it answers, and gives the times just before and just after the run."""
    before = datetime.now(timezone.utc)
    run_with_input(aoni_binary, workspace, environment, arguments.split(), stop_input(transcript_path(workspace)))
    return before, datetime.now(timezone.utc)


@when(parsers.parse('the agent runs "aoni {arguments}" with the transcript'), target_fixture="result")
def run_with_transcript(aoni_binary, workspace, environment, arguments):
    return run_with_input(
        aoni_binary, workspace, environment, arguments.split(), stop_input(transcript_path(workspace))
    )


@given(parsers.parse('the agent has run "aoni {arguments}" with the input {given_input}'), target_fixture="ran")
def aoni_has_run_with_input(aoni_binary, workspace, environment, arguments, given_input):
    """Runs aoni with the input, whatever it exits with, and gives the times just before and just after the run."""
    before = datetime.now(timezone.utc)
    run_with_input(aoni_binary, workspace, environment, arguments.split(), given_input)
    return before, datetime.now(timezone.utc)


POLICY_SHAPES = {
    "": "",
    " for review": "review = true\n",
    " not for review": "review = false\n",
    " that is not TOML": "review = true\ntext = 'unclosed\n",
}


@given(parsers.re(r'a policy "(?P<policy>[^"]+)"(?P<shape>| for review| not for review| that is not TOML)$'))
def policy(workspace, policy, shape):
    """Writes .shampoo/policies/<policy>.toml in the working tree with a text and the shape named."""
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(f"{POLICY_SHAPES[shape]}text = 'The policy {policy}.'\n")


@given(
    parsers.parse(
        'the review has found a must finding of the policy "{first}", one of the policy "{second}", '
        "a task finding, an imo finding and a nit finding"
    )
)
def review_found_every_severity(aoni_binary, workspace, environment, first, second):
    """Records a review of a finding of each severity, whose first must finding also names the places that cause it."""
    mark_for_review(workspace, (first, second))
    must = must_of_the_round(aoni_binary, workspace, environment)
    findings = [
        {**must, "policy": first, "caused_by": must["at"]},
        {**must, "policy": second},
        FINDINGS["task"],
        FINDINGS["imo"],
        FINDINGS["nit"],
    ]
    result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": findings}))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the review has found the must finding {finding_id:d} left unfixed"))
def review_found_left_unfixed(aoni_binary, workspace, environment, finding_id):
    finding = {**FINDINGS["must"], "repeats": finding_id}
    result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))
    assert result.returncode == 0, result.stderr


@given("the review has found no findings, but git could not keep its tree")
def review_with_tree_not_kept(aoni_binary, workspace, environment):
    """Holds a lock file in the place of the ref of the review, the second of the change, as a git that is writing it does."""
    kept = subprocess.run(
        ["git", "for-each-ref", "--format=%(refname)", "refs/aoni/changes/"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.split()
    (first,) = kept
    lock = git_common_dir(workspace, environment) / f"{first.removesuffix('/0')}/1.lock"
    lock.touch()
    result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": []}))
    assert result.returncode == 2, result.stderr
    lock.unlink()


def add_message(path, entry):
    """Adds the line of the message to the transcript at path, which starts as a session does when it is not there yet."""
    if not path.exists():
        path.write_text(SESSION.read_text())
    with path.open("a") as transcript:
        transcript.write(json.dumps(entry) + "\n")


@given(parsers.re(r'the transcript adds a message of the model "(?P<model>[^"]+)" using ' + USAGE))
def transcript_adds_message_of_model(workspace, model, input, creation, read, output):
    entry = json.loads(message(input, creation, read, output))
    entry["message"]["model"] = model
    add_message(transcript_path(workspace), entry)


@given(parsers.re("the transcript adds a message with no model using " + USAGE))
def transcript_adds_message_without_model(workspace, input, creation, read, output):
    entry = json.loads(message(input, creation, read, output))
    del entry["message"]["model"]
    add_message(transcript_path(workspace), entry)


@given(parsers.re("the transcript adds a message whose model is a number using " + USAGE))
def transcript_adds_message_of_number_model(workspace, input, creation, read, output):
    entry = json.loads(message(input, creation, read, output))
    entry["message"]["model"] = 45
    add_message(transcript_path(workspace), entry)


@given(parsers.re("the transcript adds a message that tells no time using " + USAGE))
def transcript_adds_message_without_time(workspace, input, creation, read, output):
    entry = json.loads(message(input, creation, read, output))
    del entry["timestamp"]
    add_message(transcript_path(workspace), entry)


@given(
    parsers.re(
        r'a transcript with a message written before the branch "(?P<branch>[^"]+)" was created using '
        + USAGE.replace("?P<creation>", "?P<cached>")
    )
)
def transcript_with_message_before_branch(workspace, environment, branch, input, cached, read, output):
    """Writes the message with the time a second before the creation of the branch, to the second, as git keeps it."""
    created, _ = creation(workspace, environment, branch)
    entry = json.loads(message(input, cached, read, output))
    before = datetime.fromtimestamp(int(created.split()[0]) - 1, timezone.utc)
    entry["timestamp"] = before.strftime("%Y-%m-%dT%H:%M:%S.000Z")
    add_message(transcript_path(workspace), entry)


@given(
    parsers.re(
        r"(?:a transcript with|the transcript adds) a message using "
        + USAGE
        + r", of which (?P<short>\d+) cache creation for 5 minutes(?:, (?P<long>\d+) cache creation for an hour and (?P<thinking>\d+) thinking| and (?P<long_alone>\d+) cache creation for an hour)"
    )
)
def transcript_with_parts(workspace, input, creation, read, output, short, long, thinking, long_alone):
    """Writes the parts of the usage where Claude Code does, the thinking left out when the step names none."""
    entry = json.loads(message(input, creation, read, output))
    entry["message"]["usage"]["cache_creation"] = {
        "ephemeral_5m_input_tokens": int(short),
        "ephemeral_1h_input_tokens": int(long or long_alone),
    }
    if thinking is not None:
        entry["message"]["usage"]["output_tokens_details"] = {"thinking_tokens": int(thinking)}
    add_message(transcript_path(workspace), entry)


@given(parsers.re("another subagent transcript with a message using " + USAGE))
def another_subagent_transcript(workspace, input, creation, read, output):
    (subagents_path(workspace) / "agent-b8c7a6f5e4d3c2b1a.jsonl").write_text(message(input, creation, read, output))


@given(
    parsers.re(
        r'a transcript of a subagent of the type "(?P<kind>[^"]+)" described as "(?P<description>[^"]+)" with a message using '
        + USAGE
    )
)
def subagent_transcript_of_type(workspace, kind, description, input, creation, read, output):
    """Writes the type on the line of the message, and both in the file Claude Code keeps beside the transcript of the subagent."""
    entry = json.loads(message(input, creation, read, output))
    entry["attributionAgent"] = kind
    subagents_path(workspace).mkdir(parents=True)
    (subagents_path(workspace) / "agent-a1b2c3d4e5f6a7b8c.jsonl").write_text(json.dumps(entry) + "\n")
    (subagents_path(workspace) / "agent-a1b2c3d4e5f6a7b8c.meta.json").write_text(
        json.dumps({"agentType": kind, "description": description})
    )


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


def git_common_dir(workspace, environment):
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    return Path(common)


def telemetry_files(workspace, environment):
    """Gives the path of the one SQLite database under the git common directory and its files, found by its header, not its name."""
    files = [path for path in git_common_dir(workspace, environment).rglob("*") if path.is_file()]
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
    """Runs aoni next at the same time after each move, half of the runs in a second worktree of the same branch."""
    worktree = second_worktree(workspace, environment)
    leave = ["commit", "-q", "-a", "-m", "Change greeting again"]
    come_back = ["reset", "-q", "--hard", "HEAD~"]
    for move in [leave, come_back] * trips:
        (workspace / "greeting").write_text("third\n")
        subprocess.run(["git", *move], cwd=workspace, env=environment, check=True, capture_output=True)
        run_next_at_once(aoni_binary, environment, (workspace, worktree), times)


def second_worktree(workspace, environment):
    """Adds a worktree of the branch checked out in the workspace, and gives its directory."""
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
    return worktree


def run_next_at_once(aoni_binary, environment, directories, times):
    """Starts aoni next as many times in each of the directories before waiting for any of the runs."""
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
        for directory in directories
    ]
    ended = [(process.communicate(timeout=60)[1], process.returncode) for process in started]
    assert ended == [("", 0)] * len(started), ended


@given(parsers.parse('"aoni next" has been run {times:d} times at the same time in each of two worktrees'))
def next_has_run_at_the_same_time(aoni_binary, workspace, environment, times):
    run_next_at_once(aoni_binary, environment, (workspace, second_worktree(workspace, environment)), times)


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


@then(parsers.parse('every record on stdout names the change by the "id" of the record {index:d}'))
def records_name_change_by_record(result, index):
    records = printed_records(result)
    named = [record["change"]["id"] for record in records]
    assert named == [records[index - 1]["id"]] * len(records), result.stdout


@then(parsers.re(rf'the {KIND} record (?P<index>\d+) names its change by its own "id"'), converters={"index": int})
def record_names_change_by_itself(result, kind, index):
    record = telemetry_record(result, index, kind)
    assert record["change"]["id"] == record["id"], record


@then(parsers.parse('stdout does not contain the name of the change in the refs of aoni on the branch "{branch}"'))
def change_not_named_as_refs(workspace, environment, result, branch):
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
    assert change not in result.stdout, result.stdout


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
    """Compares the kinds of the records, those of the version of the process left out unless the step names one."""
    want = re.findall(r'"([^"]+)"', names)
    left_out = {"process-version"} - set(want)
    types = [record["type"] for record in printed_records(result)]
    assert [kind for kind in types if kind not in left_out] == want, result.stdout


@then("every record on stdout names the same change")
def records_all_name_same_change(result):
    changes = [record["change"] for record in printed_records(result)]
    assert changes and all(change == changes[0] for change in changes), changes


@then(
    parsers.re(r"the (?P<kind>state-entry|token-usage|workflow-run|change-merge|process-version) record (?P<index>\d+) was seen while the agent ran the command"),
    converters={"index": int},
)
def record_seen_during_run(result, kind, index, ran):
    """A time to the millisecond may fall up to a millisecond before the time it was taken at."""
    record = telemetry_record(result, index, kind)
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


def tokens_of(input, creation, read, output):
    """Gives the counts of a step as "tokens" has them."""
    return {"input": int(input), "cache-creation": int(creation), "cache-read": int(read), "output": int(output)}


def token_record_of(result, *counts):
    """Gives the one token-usage record that holds the counts."""
    (record,) = [record for record in telemetry_records(result, "token-usage") if record["tokens"] == tokens_of(*counts)]
    return record


@then(parsers.re(r"the token-usage record (?P<index>\d+) holds " + USAGE), converters={"index": int})
def token_record_holds(result, index, input, creation, read, output):
    record = telemetry_record(result, index, "token-usage")
    assert record["tokens"] == tokens_of(input, creation, read, output), record


@then(parsers.re(r'the token-usage record (?P<index>\d+) has the "(?P<key>state|model)" "(?P<value>[^"]+)"'), converters={"index": int})
def token_record_has(result, index, key, value):
    record = telemetry_record(result, index, "token-usage")
    assert record.get(key) == value, record


@then(parsers.re(TOKEN_RECORD_OF + r' has the "(?P<key>state|model|used-by)" "(?P<value>[^"]+)"'))
def token_record_of_counts_has(result, of_input, of_creation, of_read, of_output, key, value):
    record = token_record_of(result, of_input, of_creation, of_read, of_output)
    assert record.get(key) == value, record


@then(parsers.re(r'the token-usage record (?P<index>\d+) has no "(?P<key>state|parts)"'), converters={"index": int})
def token_record_has_no(result, index, key):
    record = telemetry_record(result, index, "token-usage")
    assert key not in record, record


@then(parsers.re(TOKEN_RECORD_OF + r' has no "(?P<key>state|model)"'))
def token_record_of_counts_has_no(result, of_input, of_creation, of_read, of_output, key):
    record = token_record_of(result, of_input, of_creation, of_read, of_output)
    assert key not in record, record


@then(parsers.re(r"the token-usage record (?P<index>\d+) has the parts (?P<parts>\{.+\})"), converters={"index": int})
def token_record_has_parts(result, index, parts):
    record = telemetry_record(result, index, "token-usage")
    assert record.get("parts") == json.loads(parts), record


@then(parsers.re("the token-usage records add up to " + USAGE))
def token_records_add_up(result, input, creation, read, output):
    want = tokens_of(input, creation, read, output)
    records = telemetry_records(result, "token-usage")
    assert {key: sum(record["tokens"][key] for record in records) for key in want} == want, result.stdout


@then(
    parsers.re(
        r"the (?P<kind>agent-review|finding-settlement|finding-dispute|thread-entry) record (?P<index>\d+) "
        r"was recorded while the agent ran the command"
    ),
    converters={"index": int},
)
def record_recorded_during_run(result, kind, index, ran):
    """A time to the millisecond may fall up to a millisecond before the time it was taken at."""
    record = telemetry_record(result, index, kind)
    before, after = ran
    assert before - timedelta(milliseconds=1) <= time_of(record, "recorded-at") <= after, (before, record, after)


@then(
    parsers.parse(
        "the agent-review record {index:d} was recorded at least {least:d} milliseconds after the agent started the command"
    )
)
def review_recorded_after(result, index, least, ran):
    record = telemetry_record(result, index, "agent-review")
    before, _ = ran
    assert time_of(record, "recorded-at") >= before + timedelta(milliseconds=least - 1), (before, record)


@then(parsers.parse("the agent-review record {index:d} is of the review {review:d}"))
def record_is_of_review(result, index, review):
    record = telemetry_record(result, index, "agent-review")
    assert record["review"] == review, record


@then(parsers.parse("the agent-review record {index:d} has the policies {policies}"))
def record_has_policies(result, index, policies):
    record = telemetry_record(result, index, "agent-review")
    assert record["policies"] == json.loads(policies), record


@then(parsers.parse("the agent-review record {index:d} has the findings {findings}"))
def record_has_findings(result, index, findings):
    record = telemetry_record(result, index, "agent-review")
    assert record["findings"] == json.loads(findings), record


@then(
    parsers.re(
        r"the (?P<kind>finding-settlement|finding-dispute) record (?P<index>\d+) "
        r"is of the finding (?P<finding>\d+) of the review (?P<review>\d+)"
    ),
    converters={"index": int, "finding": int, "review": int},
)
def record_is_of_finding(result, kind, index, finding, review):
    record = telemetry_record(result, index, kind)
    assert (record["review"], record["finding"]) == (review, finding), record


@then(parsers.parse('the finding-settlement record {index:d} has the resolution "{resolution}"'))
def record_has_resolution(result, index, resolution):
    record = telemetry_record(result, index, "finding-settlement")
    assert record["resolution"] == resolution, record


@then(
    parsers.re(
        r"the thread-entry record (?P<index>\d+) is the (?P<kind>comment|answer|reply|resolution) (?P<entry>\d+) "
        r"of the thread (?P<thread>\d+) of the review (?P<review>\d+)"
    ),
    converters={"index": int, "entry": int, "thread": int, "review": int},
)
def record_is_entry_of_thread(result, index, kind, entry, thread, review):
    record = telemetry_record(result, index, "thread-entry")
    named = (record["kind"], record["entry"], record["thread"], record["review"])
    assert named == (kind, entry, thread, review), record


CLASSIFICATION = ("severity", "policy", "untold-policy", "shift-right")


@then(parsers.parse("the thread-entry record {index:d} gives the classification {classification}"))
def record_gives_classification(result, index, classification):
    """Compares what the record has of the classification, so that a key the entry did not give fails too."""
    record = telemetry_record(result, index, "thread-entry")
    assert {key: record[key] for key in CLASSIFICATION if key in record} == json.loads(classification), record


def update_run(fake_gh, number, change):
    """Applies change to the run number the fake gh lists, as GitHub would give it from then on."""
    github = json.loads((fake_gh / "github.json").read_text())
    (run,) = [run for run in github["runs"] if run["databaseId"] == number]
    change(run)
    (fake_gh / "github.json").write_text(json.dumps(github))


@given(parsers.parse('the run {number:d} started at "{started}" and was last updated at "{updated}"'))
def run_started_at(fake_gh, number, started, updated):
    """Times the latest attempt of the run. A run is created when its first attempt starts, and stays created then."""

    def timed(run):
        if run["createdAt"] == run["startedAt"]:
            run["createdAt"] = started
        run.update({"startedAt": started, "updatedAt": updated})

    update_run(fake_gh, number, timed)


@given(parsers.parse('the event "{event}" started the run {number:d}'))
def run_started_by(fake_gh, number, event):
    update_run(fake_gh, number, lambda run: run.update({"event": event}))


@given(parsers.parse('the run {number:d} has been started again and has concluded "{conclusion}"'))
def run_started_again(fake_gh, number, conclusion):
    """Makes gh list the run with its next attempt alone, started a minute after the one before ended and updated a minute later."""

    def started_again(run):
        started = datetime.fromisoformat(run["updatedAt"]) + timedelta(minutes=1)
        updated = started + timedelta(minutes=1)
        times = {"startedAt": started, "updatedAt": updated}
        run.update({key: time.strftime("%Y-%m-%dT%H:%M:%SZ") for key, time in times.items()}, conclusion=conclusion)

    update_run(fake_gh, number, started_again)


@then("the attempts recorded are:")
def attempts_recorded(result, datatable):
    """Compares every workflow-run record, in any order, as gh lists the runs read at once in an order of its own."""
    keys, *rows = datatable
    records = [[record[key] for key in keys] for record in telemetry_records(result, "workflow-run")]
    want = [[int(cell) if key == "run" else cell for key, cell in zip(keys, row)] for row in rows]
    assert sorted(records) == sorted(want), result.stdout


@then(
    parsers.parse(
        'the workflow-run record {index:d} was created at "{created}", started at "{started}" and was last updated at "{updated}"'
    )
)
def attempt_timed(result, index, created, started, updated):
    record = telemetry_record(result, index, "workflow-run")
    assert (record["created-at"], record["started-at"], record["updated-at"]) == (created, started, updated), record


@then(parsers.parse("the run {first:d} was seen before the run {second:d}"))
def run_seen_before(result, first, second):
    seen = {record["run"]: time_of(record, "seen-at") for record in telemetry_records(result, "workflow-run")}
    assert seen[first] < seen[second], seen


@then("aoni has asked gh for the pull requests, the runs and the reviews alone, once each")
def gh_asked_for_decision_alone(fake_gh):
    calls = [call[:2] if call[0] != "api" else call[-1:] for call in fake_calls(fake_gh)]
    assert calls == [["pr", "list"], ["run", "list"], ["repos/{owner}/{repo}/pulls/1/reviews"]], calls


@given(parsers.parse("the pull request is the number {number:d} on GitHub"))
def pull_request_numbered(fake_gh, number):
    update_pull_request(fake_gh, lambda pr: pr.update({"number": number}))


@given(parsers.re(r'the reviews on the pull request were given at (?P<times>"[^"]+"(?:, "[^"]+")* and "[^"]+")'))
def reviews_given_at(fake_gh, times):
    """Times every review of the pull request, in the order they were given."""

    def timed(pr):
        for review, time in zip(pr["reviews"], re.findall(r'"([^"]+)"', times), strict=True):
            review["submitted_at"] = time

    update_pull_request(fake_gh, timed)


@given("the measures of the merged changes can no longer be read")
def measures_broken(workspace, environment):
    """Puts a file in place of the directory of the statistics records, before a change is merged."""
    (git_common_dir(workspace, environment) / "aoni" / "statistics").touch(exist_ok=False)


@then(
    parsers.parse("the change-merge record {index:d} is of the pull request {number:d}, opened when GitHub tells")
)
def merge_is_of_pull_request(fake_gh, result, index, number):
    record = telemetry_record(result, index, "change-merge")
    (pr,) = json.loads((fake_gh / "github.json").read_text())["pull_requests"]
    opened = pr["createdAt"].replace("Z", ".000Z")
    assert (record["pull-request"], record["opened-at"]) == (number, opened), record


@then(parsers.parse("the change-merge record {index:d} has {added:d} lines added and {deleted:d} deleted"))
def merge_has_lines(result, index, added, deleted):
    record = telemetry_record(result, index, "change-merge")
    assert record["changed-lines"] == {"added": added, "deleted": deleted}, record


@then(parsers.parse("the change-merge record {index:d} has the approval {approval}"))
def merge_has_approval(result, index, approval):
    record = telemetry_record(result, index, "change-merge")
    assert record["approval"] == json.loads(approval), record


@then(parsers.parse("the change-merge record {index:d} has {count:d} reviewers"))
def merge_has_reviewers(result, index, count):
    record = telemetry_record(result, index, "change-merge")
    assert record["reviewers"] == count, record


@then(
    parsers.parse(
        'the change-merge record {index:d} has {count:d} reviewers, the last of whom approved at "{reviewed}"'
    )
)
def merge_was_reviewed(result, index, count, reviewed):
    record = telemetry_record(result, index, "change-merge")
    assert (record["reviewers"], record["reviewed-at"]) == (count, reviewed), record


@then(parsers.re(rf"aoni has run {NAMES} alone, in this order"))
def gh_run_alone(fake_gh, names):
    calls = [" ".join(["gh", *(call[:1] if call[0] == "api" else call[:2])]) for call in fake_calls(fake_gh)]
    assert calls == re.findall(r'"([^"]+)"', names), calls


PROCESS_PARTS = {"rule": "rules", "check": "checks", "policy": "policies"}


def version_of(record):
    """Gives what the record tells of the version of the process, without what tells the record and the change."""
    return {key: record[key] for key in ("aoni", "settings", *PROCESS_PARTS.values()) if key in record}


def digest(path):
    """Gives the first 16 hexadecimal digits of the SHA-256 of the content of the file, with each CR LF as LF."""
    return hashlib.sha256(path.read_bytes().replace(b"\r\n", b"\n")).hexdigest()[:16]


@then(parsers.parse("the process-version record {index:d} tells the version of the files in the working tree"))
def version_is_of_working_tree(workspace, result, index):
    configuration = workspace / ".shampoo"
    want = {
        part: {path.stem: digest(path) for path in (configuration / part).glob("*.toml")}
        for part in PROCESS_PARTS.values()
    }
    if (configuration / "settings.toml").exists():
        want["settings"] = digest(configuration / "settings.toml")
    record = telemetry_record(result, index, "process-version")
    assert {key: value for key, value in version_of(record).items() if key != "aoni"} == want, record


@then(
    parsers.re(
        r'the process-version record (?P<index>\d+) has the "(?P<key>aoni|settings|rules|checks|policies)" (?P<value>.+)'
    ),
    converters={"index": int},
)
def version_has(result, index, key, value):
    record = telemetry_record(result, index, "process-version")
    assert key in record and record[key] == json.loads(value), record


@then(
    parsers.re(
        r"the process-version records (?P<first>\d+) and (?P<second>\d+) differ in the "
        r'(?:(?P<part>rule|check|policy) "(?P<name>[^"]+)"|(?P<key>aoni|settings)) alone'
    ),
    converters={"first": int, "second": int},
)
def versions_differ_in(result, first, second, part, name, key):
    """Compares the two records file by file, a file only one of them tells being one they differ in."""

    def files(record):
        version = version_of(record)
        named = {(kind, file): told for kind in PROCESS_PARTS.values() for file, told in version.pop(kind).items()}
        return {**version, **named}

    former, latter = [files(telemetry_record(result, index, "process-version")) for index in (first, second)]
    differing = {file for file in {**former, **latter} if former.get(file) != latter.get(file)}
    assert differing == {key or (PROCESS_PARTS[part], name)}, (former, latter)


@then(parsers.parse("the process-version records {first:d} and {second:d} tell the same version"))
def versions_are_same(result, first, second):
    former, latter = [version_of(telemetry_record(result, index, "process-version")) for index in (first, second)]
    assert former == latter, (former, latter)


@given(parsers.parse('the release "{tag}" of aoni has run "{arguments}"'))
def release_has_run(tmp_path, workspace, environment, tag, arguments):
    aoni_has_run(build_release(tmp_path, tag), workspace, environment, arguments)


@given(parsers.parse('git ignores "{pattern}"'))
def git_ignores(workspace, environment, pattern):
    """Tells git in the clone alone, so that no file of the working tree says so."""
    (git_common_dir(workspace, environment) / "info" / "exclude").write_text(f"{pattern}\n")


@then(parsers.parse('"aoni {arguments}" run again tells nothing on stderr'))
def tells_nothing_again(aoni_binary, workspace, environment, arguments):
    again = subprocess.run(
        [str(aoni_binary), *arguments.split()], cwd=workspace, env=environment, capture_output=True, text=True
    )
    assert again.stderr == "", again.stderr


@given(parsers.parse('the agent has run "aoni next --wait", and the policy "{name}" was written once it waited'))
def policy_written_during_wait(aoni_binary, workspace, environment, name):
    """Writes the policy when aoni next has told on stderr that it waits, before the next check of the wait."""
    waiting = subprocess.Popen(
        [str(aoni_binary), "next", "--wait"],
        cwd=workspace,
        env=environment,
        stdin=subprocess.DEVNULL,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    waiting.stderr.readline()
    policy(workspace, name, "")
    _, errors = waiting.communicate(timeout=60)
    assert waiting.returncode == 0, errors


@then(parsers.parse('stdout does not contain "{text}"'))
def stdout_does_not_contain(result, text):
    assert text not in result.stdout, result.stdout
