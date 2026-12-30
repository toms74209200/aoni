import json
import re
import shutil
import subprocess
import time
from datetime import datetime, timedelta, timezone

import pytest
from pytest_bdd import given, parsers, scenarios, then, when

from conftest import (
    COMMENT,
    FINDINGS,
    REPLIES,
    REPO_ROOT,
    RESOLUTION,
    USAGE,
    add_fake_run,
    change_approved,
    changed_files,
    commit,
    git,
    message,
    open_threads,
    other_clone,
    own_records,
    pull_request,
    question_answered,
    question_asked,
    review_found_no_findings,
    run,
    run_review,
    run_with_input,
    scope_agreed,
    telemetry_files,
    transcript_path,
    update_pull_request,
    work_declared_done,
    write_fake_gh,
)

scenarios(str(REPO_ROOT / "features" / "telemetry-skill.feature"))

SKILL = REPO_ROOT / "skills" / "aoni-telemetry" / "SKILL.md"

PER_CHANGE = ("3. Where tokens go", 2)

QUERY = r'the query (?P<number>\d+) of "(?P<section>[^"]+)"'

FILE = r'the file "(?P<file>[^"]+)"'

NUMBER = {"number": int}


@pytest.fixture(autouse=True)
def jq():
    """Fails the scenario before its first step where the queries cannot run."""
    assert shutil.which("jq"), f"jq is not on the PATH, and the queries of {SKILL} need it: install jq 1.6 or later"


@pytest.fixture(autouse=True)
def times():
    """Gives when the scenario started, to which a step may add the time it notes."""
    return {"started": datetime.now(timezone.utc)}


@given("the time has been noted")
def time_noted(times):
    times["noted"] = datetime.now(timezone.utc)


def section_of(heading):
    """Gives the text of the skill from its heading to the next."""
    (text,) = re.findall(rf"^## {re.escape(heading)}\n(.*?)(?=^## |\Z)", SKILL.read_text(), re.M | re.S)
    return text


def queries_of(text):
    return re.findall(r"^```sh\n(.*?)^```$", text, re.M | re.S)


def query_of(section, number):
    """Gives the query of the section by its place, counted from 1."""
    return queries_of(section_of(section))[number - 1]


def query_for(section, number, file):
    query = query_of(section, number)
    assert "<file>" in query, query
    return query.replace("<file>", file)


def told_apart_by(query, section, day):
    """Puts what the section gives for a process change outside the files where it says to, with the day."""
    (inserted,) = re.findall(r"`([^`]*<day>[^`]*)`", section_of(section))
    (place,) = re.findall(r"Put this before `([^`]+)` in the query above", section_of(section))
    assert query.count(place) == 1, query
    return query.replace(place, f"{inserted.replace('<day>', day)} {place}")


@pytest.fixture
def ask(aoni_binary, tmp_path, workspace, environment):
    """Gives a function that runs a query in a shell with aoni on the PATH, and gives what it prints."""
    programs = tmp_path / "agent-bin"
    programs.mkdir()
    (programs / "aoni").symlink_to(aoni_binary)

    def print_of(query, given=""):
        result = subprocess.run(
            ["sh", "-c", query],
            cwd=workspace,
            env={**environment, "PATH": f"{programs}:{environment['PATH']}"},
            input=given,
            capture_output=True,
            text=True,
        )
        assert (result.returncode, result.stderr) == (0, ""), result.stderr
        return result.stdout

    return print_of


def objects(text):
    """Gives the JSON objects of the text, each on one line or on several."""
    decoder, found, rest = json.JSONDecoder(), [], text.strip()
    while rest:
        value, end = decoder.raw_decode(rest)
        found.append(value)
        rest = rest[end:].lstrip()
    return found


def is_told(want, printed, times):
    """Tells whether what a query printed is what a step gives, with the words for times and numbers the feature states.

    A time may be a second early, as git keeps the creation of a branch to the second.
    """
    if isinstance(want, dict):
        return (
            isinstance(printed, dict)
            and want.keys() == printed.keys()
            and all(is_told(want[key], printed[key], times) for key in want)
        )
    if isinstance(want, list):
        return (
            isinstance(printed, list)
            and len(want) == len(printed)
            and all(is_told(*pair, times) for pair in zip(want, printed))
        )
    if want == "before the time noted":
        return is_told("during the scenario", printed, times) and datetime.fromisoformat(printed) <= times["noted"]
    if want == "after the time noted":
        return is_told("during the scenario", printed, times) and datetime.fromisoformat(printed) > times["noted"]
    time_told = re.fullmatch(r"during the scenario|(\d+) days ago", str(want))
    if time_told:
        before, a_second = timedelta(days=int(time_told[1] or 0)), timedelta(seconds=1)
        return (
            isinstance(printed, str)
            and times["started"] - before - a_second <= datetime.fromisoformat(printed) <= datetime.now(timezone.utc) - before
        )
    between = re.fullmatch(r"([\d.]+) to ([\d.]+)", str(want))
    if between:
        return isinstance(printed, int | float) and float(between[1]) <= printed <= float(between[2])
    return type(want) is type(printed) and want == printed


def assert_told(want, printed, times):
    assert is_told(objects(want), objects(printed), times), printed


@when(parsers.re(rf"the agent runs {QUERY}$"), converters=NUMBER, target_fixture="printed")
def run_query(ask, number, section):
    return ask(query_of(section, number))


@when(parsers.re(rf"the agent runs {QUERY} for {FILE}$"), converters=NUMBER, target_fixture="printed")
def run_query_for_file(ask, number, section, file):
    return ask(query_for(section, number, file))


@then("it prints")
def it_prints(printed, docstring, times):
    assert_told(docstring, printed, times)


@then(parsers.re(rf"{QUERY} prints$"), converters=NUMBER)
def query_prints(ask, number, section, docstring, times):
    assert_told(docstring, ask(query_of(section, number)), times)


@then(parsers.re(rf"{QUERY} for {FILE} prints$"), converters=NUMBER)
def query_prints_for_file(ask, number, section, file, docstring, times):
    assert_told(docstring, ask(query_for(section, number, file)), times)


@then(parsers.re(rf"{QUERY} for {FILE} prints the versions$"), converters=NUMBER)
def query_prints_versions(ask, number, section, file, datatable):
    """Compares the columns of the table alone, of every row the query prints."""
    keys, *rows = datatable
    printed = objects(ask(query_for(section, number, file)))
    assert [[row[key] for key in keys] for row in printed] == rows, printed


@then(parsers.re(rf"{QUERY} on the rows of {FILE} prints$"), converters=NUMBER)
def query_prints_on_rows(ask, number, section, file, docstring, times):
    rows = ask(query_for(*PER_CHANGE, file))
    assert_told(docstring, ask(query_of(section, number), rows), times)


@then(
    parsers.re(rf"{QUERY} on the rows of {FILE}, told apart by the day (?P<days>\d+) days ago, prints$"),
    converters={**NUMBER, "days": int},
)
def query_prints_told_apart(ask, number, section, file, days, docstring, times):
    rows = ask(query_for(*PER_CHANGE, file))
    day = (datetime.now(timezone.utc) - timedelta(days=days)).strftime("%Y-%m-%d")
    assert_told(docstring, ask(told_apart_by(query_of(section, number), section, day), rows), times)


@then('its "merged" is the "seen-at" of the change-merge record with "reviewers"')
def merged_is_of_record_with_reviewers(aoni_binary, workspace, environment, printed):
    records = [record for record in own_records(aoni_binary, workspace, environment) if record["type"] == "change-merge"]
    (seen,) = [record["seen-at"] for record in records if "reviewers" in record]
    assert len(records) == 2 and records[0]["seen-at"] < seen, records
    assert [row["merged"] for row in objects(printed)] == [seen], printed


@when("the agent runs each query of the skill", target_fixture="printed_by_place")
def run_each_query(ask):
    """Gives what each query prints by its section and its place, with nothing on the stdin of the one that reads the rows of another."""
    text = SKILL.read_text()
    printed = {
        (heading, place): ask(query)
        for heading in re.findall(r"^## (.+)$", text, re.M)
        for place, query in enumerate(queries_of(section_of(heading)), start=1)
    }
    assert len(printed) == len(queries_of(text)) > 0, printed
    return printed


@then("every other query prints nothing")
def other_queries_print_nothing(printed_by_place):
    printing = [section for (section, _), printed in printed_by_place.items() if printed != ""]
    assert printing == ["1. Where the policies have holes"], printed_by_place


POLICY_SHAPES = {
    "": "text = 'The policy {}.'\n",
    " for review": "review = true\ntext = 'The policy {}.'\n",
    " for review that is clearer": "review = true\ntext = 'The policy {}, clearer.'\n",
    " that is not TOML": "text = 'The policy {}.\n",
}


@given(parsers.re(r'a policy "(?P<policy>[^"]+)"(?P<shape>| for review| for review that is clearer| that is not TOML)$'))
def policy(workspace, policy, shape):
    """Writes .shampoo/policies/<policy>.toml in the working tree with a text and the shape named."""
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(POLICY_SHAPES[shape].format(policy))


@given(parsers.parse('the policy "{policy}" is a directory'))
def policy_is_directory(workspace, policy):
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.unlink()
    path.mkdir()


@given("the directory of the policies is a file")
def policies_are_file(workspace):
    path = workspace / ".shampoo" / "policies"
    shutil.rmtree(path)
    path.touch()


@given(parsers.parse('the branch "{branch}" created from "{base}" {days:d} days ago'))
def branch_created_days_ago(workspace, environment, branch, base, days):
    earlier = {**environment, "GIT_COMMITTER_DATE": f"{int(time.time()) - days * 24 * 60 * 60} +0000"}
    git(workspace, earlier, "switch", "-q", "-c", branch, base)


@given(parsers.re(r'the review has found (?:a must finding of the policy|must findings of the policies) (?P<policies>"[^"]+"(?:(?:, | and )"[^"]+")*)$'))
def review_found_musts(aoni_binary, workspace, environment, policies):
    findings = [{**FINDINGS["must"], "policy": policy} for policy in re.findall(r'"([^"]+)"', policies)]
    result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": findings}))
    assert result.returncode == 0, result.stderr


@given(parsers.parse('the review has found the must finding {finding_id:d} of the policy "{policy}" unfixed'))
def review_found_unfixed(aoni_binary, workspace, environment, finding_id, policy):
    finding = {**FINDINGS["must"], "policy": policy, "repeats": finding_id}
    result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))
    assert result.returncode == 0, result.stderr


@given(
    parsers.re(
        r"the human has resolved a thread with (?P<resolution>\{.*\}) "
        r"that the agent (?P<stance>answered|agreed to) with (?P<reply>\{.*\})$"
    )
)
def thread_resolved(aoni_binary, workspace, environment, resolution, stance, reply):
    """Records a comment of the human, the reply of the agent and the resolution, each with the classification given.

    The change stays in HumanReview after the threads the agent answered, and goes back to Editing for a fix after one
    it agreed to.
    """
    replied = REPLIES["agree" if stance == "agreed to" else "push-back"]
    comment = run_with_input(aoni_binary, workspace, environment, ["answer"], json.dumps(COMMENT))
    assert comment.returncode == 0, comment.stderr
    thread = open_threads(aoni_binary, workspace, environment)[-1]["id"]
    for arguments, given_input in (
        (["review", "--reply", str(thread)], {**replied, **json.loads(reply)}),
        (["answer"], {**RESOLUTION, "thread": thread, **json.loads(resolution)}),
    ):
        result = run_with_input(aoni_binary, workspace, environment, arguments, json.dumps(given_input))
        assert result.returncode == 0, result.stderr


@given(parsers.re("the transcript has a message with no time using " + USAGE))
def transcript_has_message_without_time(workspace, input, creation, read, output):
    entry = json.loads(message(input, creation, read, output))
    del entry["timestamp"]
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(json.dumps(entry) + "\n")


@given(parsers.re(r'the transcript has a message of the model "(?P<model>[^"]+)" using ' + USAGE))
def transcript_has_message_of_model(workspace, model, input, creation, read, output):
    entry = json.loads(message(input, creation, read, output))
    entry["message"]["model"] = model
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(json.dumps(entry) + "\n")


@given(parsers.parse("the pull request {number:d} has been open for {days:d} days"))
def pull_request_open_for(fake_gh, workspace, environment, number, days):
    """Makes gh give the pull request of the branch checked out, with its commits, as the only one."""
    branch = git(workspace, environment, "branch", "--show-current").strip()
    commits = [commit(workspace, environment, sha) for sha in git(workspace, environment, "rev-list", "--reverse", "master..").split()]
    files = changed_files(workspace, environment)
    created = time.time() - days * 24 * 60 * 60
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, created=created, files=files, number=number)])


@given("the pull request has the runs")
def pull_request_has_runs(fake_gh, workspace, environment, datatable):
    """Makes gh list these runs alone, all on the branch head and on one day, each created at the start of its first attempt."""
    github = json.loads((fake_gh / "github.json").read_text())
    created = {run["databaseId"]: run["createdAt"] for run in github["runs"]}
    github["runs"] = []
    (fake_gh / "github.json").write_text(json.dumps(github))
    keys, *rows = datatable
    for row in rows:
        told = dict(zip(keys, row))
        number, head = int(told["run"]), commit(workspace, environment)["oid"]
        times = {"startedAt": f"2026-12-29T{told['started']}Z", "updatedAt": f"2026-12-29T{told['ended']}Z"}
        listed = run(workspace, environment, told["workflow"], number, head, "completed", told["conclusion"])
        add_fake_run(fake_gh, {**listed, **times, "createdAt": created.get(number, times["startedAt"]), "event": told["event"]})


@given(parsers.parse('"{reviewer}" has approved the pull request {minutes:d} minutes after it was opened'))
def approved_after(fake_gh, workspace, environment, reviewer, minutes):
    oid = commit(workspace, environment)["oid"]

    def approved(pr):
        submitted = datetime.fromisoformat(pr["createdAt"]) + timedelta(minutes=minutes)
        pr["reviews"].append(
            {
                "id": len(pr["reviews"]) + 1,
                "user": {"login": reviewer, "type": "User"},
                "body": "",
                "state": "APPROVED",
                "submitted_at": submitted.strftime("%Y-%m-%dT%H:%M:%SZ"),
                "commit_id": oid,
                "author_association": "MEMBER",
            }
        )

    update_pull_request(fake_gh, approved)


@given(parsers.parse("the change has been merged as the pull request {number:d} with nothing more found"))
def merged_with_nothing_found(aoni_binary, workspace, environment, fake_gh, number):
    """Takes the change from Editing through a review with no findings and the approval of the human to its merge by aoni next."""
    guard = run_with_input(aoni_binary, workspace, environment, ["guard", "task"], None)
    assert guard.returncode == 0, guard.stderr
    review_found_no_findings(aoni_binary, workspace, environment)
    change_approved(aoni_binary, workspace, environment)
    pull_request_open_for(fake_gh, workspace, environment, number, 0)
    merged = run_with_input(aoni_binary, workspace, environment, ["next"], None)
    assert merged.returncode == 0, merged.stderr
    assert json.loads(merged.stdout)["state"] == "Merged", merged.stdout


DONE_IN_CLONE = {
    "the scope of the change has been agreed": scope_agreed,
    "a question has been asked": question_asked,
    "the question has been answered": question_answered,
    "the work of the change has been declared done": work_declared_done,
    "the review has found no findings": review_found_no_findings,
    "the change has been approved": change_approved,
}


@given(parsers.re(rf"in both clones (?P<done>{'|'.join(DONE_IN_CLONE)})$"))
def done_in_both_clones(aoni_binary, workspace, environment, done):
    for clone in (workspace, other_clone(workspace)):
        DONE_IN_CLONE[done](aoni_binary, clone, environment)


@given("another clone, copied from this one with its change under way")
def clone_copied(workspace):
    shutil.copytree(workspace, other_clone(workspace), symlinks=True)


@given(parsers.parse('the other clone has the commits of the branch "{branch}" on a branch it created {days:d} days ago'))
def other_clone_has_branch(workspace, environment, branch, days):
    clone = other_clone(workspace)
    git(clone, environment, "fetch", "-q", str(workspace), branch)
    start = git(clone, environment, "merge-base", "FETCH_HEAD", "origin/HEAD").strip()
    branch_created_days_ago(clone, environment, branch, start, days)
    git(clone, environment, "merge", "-q", "--ff-only", "FETCH_HEAD")


@given('the other clone has run "aoni next"')
def other_clone_ran_next(aoni_binary, workspace, environment):
    result = run_with_input(aoni_binary, other_clone(workspace), environment, ["next"], None)
    assert result.returncode == 0, result.stderr


@given('the agent has run "aoni next", which merged the pull request, and the other clone found it merged before that ended')
def merged_and_found_merged(aoni_binary, tmp_path, workspace, environment, fake_gh):
    """Puts first on the PATH of the agent a gh that runs aoni next in the other clone once it has merged, before it answers."""
    programs = tmp_path / "slow-gh"
    programs.mkdir()
    gh = programs / "gh"
    gh.write_text(
        f"#!/bin/sh\n'{fake_gh}/gh' \"$@\" || exit\n[ \"$1 $2\" = 'pr merge' ] || exit 0\n"
        f"cd '{other_clone(workspace)}' && PATH='{environment['PATH']}' '{aoni_binary}' next >'{tmp_path}/found' 2>&1\n"
    )
    gh.chmod(0o755)
    slow = {**environment, "PATH": f"{programs}:{environment['PATH']}"}
    merged = run_with_input(aoni_binary, workspace, slow, ["next"], None)
    assert merged.returncode == 0, merged.stderr
    found = (tmp_path / "found").read_text()
    assert [json.loads(told)["state"] for told in (merged.stdout, found)] == ["Merged"] * 2, (merged.stdout, found)


@given("the telemetry has been lost")
def telemetry_lost(workspace, environment):
    """Deletes the files of the telemetry, leaving the ledger as it is."""
    _, files = telemetry_files(workspace, environment)
    for path in files:
        path.unlink()


@given("the telemetry can be read and written again")
def telemetry_repaired(kept_telemetry):
    """Puts the files of the telemetry back as they were in place of the directory."""
    min(kept_telemetry, key=lambda path: len(path.name)).rmdir()
    for path, content in kept_telemetry.items():
        path.write_bytes(content)


@given(parsers.parse('a check "{name}" that makes the telemetry readable and writable again'))
def check_that_repairs_telemetry(tmp_path, workspace, kept_telemetry, name):
    """Has the check put the files of the telemetry back, so that the command that runs it cannot record at its start, but can at its end."""
    kept = tmp_path / "kept-telemetry"
    kept.mkdir()
    for path, content in kept_telemetry.items():
        (kept / path.name).write_bytes(content)
    database = min(kept_telemetry, key=lambda path: len(path.name))
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f"command = {json.dumps(f"rmdir '{database}' && cp '{kept}'/* '{database.parent}'")}\n")
