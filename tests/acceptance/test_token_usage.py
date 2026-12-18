import json
import os
import pty
import secrets
import subprocess
import tempfile
import time
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT, changed_files, commit, pull_request, write_fake_gh

scenarios(str(REPO_ROOT / "features" / "token-usage.feature"))

USAGE = r"(?P<input>\d+) input, (?P<creation>\d+) cache creation, (?P<read>\d+) cache read and (?P<output>\d+) output tokens"

SESSION = Path(__file__).resolve().parent / "transcripts" / "session.jsonl"


def transcript_path(workspace):
    """Gives the transcript of the agent, outside the working tree, as Claude Code keeps it under ~/.claude/projects."""
    return workspace.parent / "transcript.jsonl"


def subagents_path(workspace):
    """Gives the directory of the transcripts of the subagents, which Claude Code keeps beside the transcript, named after it without its extension."""
    return transcript_path(workspace).with_suffix("") / "subagents"


def subagent_transcript_path(workspace):
    return subagents_path(workspace) / "agent-a1b2c3d4e5f6a7b8c.jsonl"


def message(input, creation, read, output):
    """Gives one line of an assistant message using the tokens given, as Claude Code writes it."""
    entry = {
        "type": "assistant",
        "uuid": secrets.token_hex(16),
        "message": {
            "id": f"msg_{secrets.token_hex(12)}",
            "type": "message",
            "role": "assistant",
            "model": "claude-opus-4-5",
            "content": [{"type": "text", "text": "Done."}],
            "usage": {
                "input_tokens": int(input),
                "cache_creation_input_tokens": int(creation),
                "cache_read_input_tokens": int(read),
                "output_tokens": int(output),
            },
        },
    }
    return json.dumps(entry) + "\n"


def run(aoni_binary, workspace, environment, arguments, given):
    return subprocess.run(
        [str(aoni_binary), *arguments],
        cwd=workspace,
        env=environment,
        input=given,
        capture_output=True,
        text=True,
    )


def stopped(result):
    """Asserts that aoni hook task answered the stop, whatever its guard decided, without failing itself."""
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["code"] != 2, result.stdout


def stop_input(path):
    return json.dumps(
        {
            "session_id": secrets.token_hex(16),
            "transcript_path": str(path),
            "hook_event_name": "Stop",
            "stop_hook_active": False,
        }
    )


@given(parsers.re("a transcript with a message using " + USAGE))
def transcript_with_message(workspace, input, creation, read, output):
    """Writes the lines of the start of a session that use no tokens, then the message."""
    transcript_path(workspace).write_text(SESSION.read_text() + message(input, creation, read, output))


@given(parsers.re("a subagent transcript with a message using " + USAGE))
def subagent_transcript_with_message(workspace, input, creation, read, output):
    subagent_transcript_path(workspace).parent.mkdir(parents=True, exist_ok=True)
    subagent_transcript_path(workspace).write_text(message(input, creation, read, output))


@given(parsers.re("a subagent transcript with a message written twice using " + USAGE))
def subagent_transcript_with_message_twice(workspace, input, creation, read, output):
    """Writes the message on two lines of the same id, each with its own uuid, as Claude Code writes a message of two parts."""
    first = json.loads(message(input, creation, read, output))
    second = json.loads(message(input, creation, read, output))
    second["message"]["id"] = first["message"]["id"]
    subagent_transcript_path(workspace).parent.mkdir(parents=True, exist_ok=True)
    subagent_transcript_path(workspace).write_text(json.dumps(first) + "\n" + json.dumps(second) + "\n")


@given("a subagent transcript with the last message of the transcript")
def subagent_transcript_with_message_of_transcript(workspace):
    """Writes the last line of the transcript, its id and its usage, as the line of a message of the subagent with its own uuid."""
    entry = json.loads(transcript_path(workspace).read_text().splitlines()[-1])
    entry["uuid"] = secrets.token_hex(16)
    subagent_transcript_path(workspace).parent.mkdir(parents=True, exist_ok=True)
    subagent_transcript_path(workspace).write_text(json.dumps(entry) + "\n")


@given(parsers.re('a file in the subagents directory whose name does not end in ".jsonl" with a message using ' + USAGE))
def subagents_file_not_jsonl(workspace, input, creation, read, output):
    """Writes the message in JSON Lines under a name that the glob of "*.jsonl" leaves out."""
    subagents_path(workspace).mkdir(parents=True, exist_ok=True)
    (subagents_path(workspace) / "agent-a1b2c3d4e5f6a7b8c.json").write_text(message(input, creation, read, output))


@given(parsers.re("a subagent transcript in a directory under the subagents directory with a message using " + USAGE))
def subagent_transcript_in_subdirectory(workspace, input, creation, read, output):
    nested = subagents_path(workspace) / "nested"
    nested.mkdir(parents=True, exist_ok=True)
    (nested / "agent-a1b2c3d4e5f6a7b8c.jsonl").write_text(message(input, creation, read, output))


@given(parsers.re("the subagent transcript adds a message using " + USAGE))
def subagent_transcript_adds_message(workspace, input, creation, read, output):
    with subagent_transcript_path(workspace).open("a") as transcript:
        transcript.write(message(input, creation, read, output))


@given(parsers.re("a transcript with a message written twice using " + USAGE))
def transcript_with_message_twice(workspace, input, creation, read, output):
    """Writes the message on two lines of the same id, each with its own uuid, as Claude Code writes a message of two parts."""
    first = json.loads(message(input, creation, read, output))
    second = json.loads(message(input, creation, read, output))
    second["message"]["id"] = first["message"]["id"]
    transcript_path(workspace).write_text(SESSION.read_text() + json.dumps(first) + "\n" + json.dumps(second) + "\n")


@given(parsers.re("the transcript writes the message again using " + USAGE))
def transcript_writes_message_again(workspace, input, creation, read, output):
    """Adds a line of the id of the last message, with its own uuid and the usage given, as Claude Code writes a later part of a message."""
    last = json.loads(transcript_path(workspace).read_text().splitlines()[-1])
    entry = json.loads(message(input, creation, read, output))
    entry["message"]["id"] = last["message"]["id"]
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(json.dumps(entry) + "\n")


@given(parsers.re("the transcript adds a message using " + USAGE))
def transcript_adds_message(workspace, input, creation, read, output):
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(message(input, creation, read, output))


@given("the transcript adds a line that is not JSON")
def transcript_adds_line_not_json(workspace):
    """Adds a message using tokens without its closing brace, so that only a reader of JSON leaves its usage out."""
    line = message(10, 20, 30, 40)
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(line.rstrip("\n")[:-1] + "\n")


@given("the transcript adds a message with no usage")
def transcript_adds_message_without_usage(workspace):
    entry = json.loads(message(10, 20, 30, 40))
    del entry["message"]["usage"]
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(json.dumps(entry) + "\n")


@given(parsers.re("the transcript adds a message with no id using " + USAGE))
def transcript_adds_message_without_id(workspace, input, creation, read, output):
    entry = json.loads(message(input, creation, read, output))
    del entry["message"]["id"]
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(json.dumps(entry) + "\n")


@given(parsers.re("the transcript has been started again with a message using " + USAGE))
def transcript_started_again(workspace, input, creation, read, output):
    """Writes the transcript again with only the message, so that it is shorter than what the stop before read."""
    before = transcript_path(workspace).stat().st_size
    transcript_path(workspace).write_text(message(input, creation, read, output))
    assert transcript_path(workspace).stat().st_size < before


@given(parsers.re("the transcript has written half of a message using " + USAGE), target_fixture="rest")
def transcript_writes_half(workspace, input, creation, read, output):
    line = message(input, creation, read, output)
    half = len(line) // 2
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(line[:half])
    return line[half:]


@given("the transcript has written the rest of the message")
def transcript_writes_rest(workspace, rest):
    with transcript_path(workspace).open("a") as transcript:
        transcript.write(rest)


@given("the agent has stopped with the transcript")
def stopped_with_transcript(aoni_binary, workspace, environment):
    stopped(run(aoni_binary, workspace, environment, ["hook", "task"], stop_input(transcript_path(workspace))))


@given("the agent has stopped with a transcript that does not exist")
def stopped_with_missing_transcript(aoni_binary, workspace, environment):
    """Names the transcript before Claude Code has written it, and asserts that the guard ran as it would without it."""
    assert not transcript_path(workspace).exists()
    result = run(aoni_binary, workspace, environment, ["hook", "task"], stop_input(transcript_path(workspace)))
    stopped(result)
    assert json.loads(result.stdout)["code"] == 0, result.stdout


@given("the agent has stopped with a subagent transcript that cannot be read")
def stopped_with_unreadable_subagent_transcript(aoni_binary, workspace, environment):
    """Puts as the subagent transcript a directory, which cannot be read as a file, and asserts that the stop failed as aoni fails."""
    subagent_transcript_path(workspace).mkdir(parents=True)
    result = run(aoni_binary, workspace, environment, ["hook", "task"], stop_input(transcript_path(workspace)))
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["code"] == 2, result.stdout


@given("the subagent transcript has been removed")
def subagent_transcript_removed(workspace):
    subagent_transcript_path(workspace).rmdir()


@given("the agent has stopped on the default branch with the transcript")
def stopped_on_default_branch(aoni_binary, workspace, environment):
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    subprocess.run(["git", "switch", "-q", "master"], cwd=workspace, env=environment, check=True, capture_output=True)
    stopped(run(aoni_binary, workspace, environment, ["hook", "task"], stop_input(transcript_path(workspace))))
    subprocess.run(["git", "switch", "-q", branch], cwd=workspace, env=environment, check=True, capture_output=True)


@given("the agent has edited with the transcript")
def edited_with_transcript(aoni_binary, workspace, environment):
    """Runs aoni hook edit with the input of Claude Code's PostToolUse hook, which names the transcript as the Stop hook does."""
    given = json.dumps(
        {
            "session_id": secrets.token_hex(16),
            "transcript_path": str(transcript_path(workspace)),
            "hook_event_name": "PostToolUse",
            "tool_name": "Edit",
            "tool_input": {"file_path": str(workspace / "greeting")},
        }
    )
    result = run(aoni_binary, workspace, environment, ["hook", "edit"], given)
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["code"] != 2, result.stdout


@given("the agent has stopped on a detached HEAD with the transcript")
def stopped_on_detached_head(aoni_binary, workspace, environment):
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    subprocess.run(["git", "switch", "-q", "--detach"], cwd=workspace, env=environment, check=True, capture_output=True)
    stopped(run(aoni_binary, workspace, environment, ["hook", "task"], stop_input(transcript_path(workspace))))
    subprocess.run(["git", "switch", "-q", branch], cwd=workspace, env=environment, check=True, capture_output=True)


@given("the agent has stopped with no input")
def stopped_with_no_input(aoni_binary, workspace, environment):
    result = run(aoni_binary, workspace, environment, ["hook", "task"], "")
    stopped(result)
    assert json.loads(result.stdout)["code"] == 0, result.stdout


@given(parsers.parse('the agent has stopped with the input "{given}"'))
def stopped_with_input(aoni_binary, workspace, environment, given):
    result = run(aoni_binary, workspace, environment, ["hook", "task"], given)
    stopped(result)
    assert json.loads(result.stdout)["code"] == 0, result.stdout


@given("the change has come to an open pull request")
def change_at_open_pull_request(aoni_binary, workspace, environment, fake_gh):
    """Takes the change from AgentReview, where its stops left it, through a review with no findings and the approval of the human to an open pull request."""
    assert run(aoni_binary, workspace, environment, ["review"], json.dumps({"findings": []})).returncode == 0
    assert run(aoni_binary, workspace, environment, ["approve"], None).returncode == 0
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", [commit(workspace, environment)], files=changed_files(workspace, environment))])


@given('"aoni next" has merged the change')
def next_merged_change(aoni_binary, workspace, environment):
    result = run(aoni_binary, workspace, environment, ["next"], None)
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["state"] == "Merged", result.stdout


@given(parsers.parse('the agent has started a change on the branch "{branch}"'))
def change_started(workspace, environment, branch):
    """Creates branch from the default branch with one commit, in the working tree of the session."""
    subprocess.run(["git", "switch", "-q", "-c", branch, "master"], cwd=workspace, env=environment, check=True, capture_output=True)
    (workspace / "farewell").write_text("goodbye\n")
    for args in (["add", "--", "farewell"], ["commit", "-q", "-m", "Add farewell"]):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@when(parsers.parse('the agent runs "aoni {arguments}" with a transcript that cannot be read'), target_fixture="result")
def run_with_unreadable_transcript(aoni_binary, workspace, environment, arguments):
    """Names as the transcript a directory, which exists and cannot be read as a file."""
    transcript_path(workspace).mkdir()
    return run(aoni_binary, workspace, environment, arguments.split(), stop_input(transcript_path(workspace)))


@when(parsers.parse('the agent runs "aoni {arguments}" with a subagent transcript that cannot be read'), target_fixture="result")
def run_with_unreadable_subagent_transcript(aoni_binary, workspace, environment, arguments):
    """Puts as the subagent transcript a directory, which the glob of "*.jsonl" finds and which cannot be read as a file."""
    subagent_transcript_path(workspace).mkdir(parents=True)
    return run(aoni_binary, workspace, environment, arguments.split(), stop_input(transcript_path(workspace)))


@when(parsers.parse('the agent runs "aoni {arguments}" with a terminal as its stdin'), target_fixture="result")
def run_with_terminal(aoni_binary, workspace, environment, arguments):
    """Runs aoni with a terminal on stdin that nobody types into, as a human running it by hand gives."""
    controller, terminal = pty.openpty()
    try:
        with tempfile.TemporaryFile("w+") as stdout, tempfile.TemporaryFile("w+") as stderr:
            started = time.monotonic()
            process = subprocess.Popen(
                [str(aoni_binary), *arguments.split()],
                cwd=workspace,
                env=environment,
                stdin=terminal,
                stdout=stdout,
                stderr=stderr,
                text=True,
            )
            try:
                process.wait(timeout=20)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
            elapsed = time.monotonic() - started
            stdout.seek(0)
            stderr.seek(0)
            result = subprocess.CompletedProcess(process.args, process.returncode, stdout.read(), stderr.read())
    finally:
        os.close(terminal)
        os.close(controller)
    result.elapsed = elapsed
    return result


@when(parsers.parse('the agent runs "aoni {arguments}" leaving stdin open'), target_fixture="result")
def run_leaving_stdin_open(aoni_binary, workspace, environment, arguments):
    with tempfile.TemporaryFile("w+") as stdout, tempfile.TemporaryFile("w+") as stderr:
        started = time.monotonic()
        process = subprocess.Popen(
            [str(aoni_binary), *arguments.split()],
            cwd=workspace,
            env=environment,
            stdin=subprocess.PIPE,
            stdout=stdout,
            stderr=stderr,
            text=True,
        )
        try:
            process.wait(timeout=20)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()
        elapsed = time.monotonic() - started
        process.stdin.close()
        stdout.seek(0)
        stderr.seek(0)
        result = subprocess.CompletedProcess(process.args, process.returncode, stdout.read(), stderr.read())
    result.elapsed = elapsed
    return result


@then(parsers.parse("it finishes within {seconds:d} seconds"))
def finishes_within(result, seconds):
    assert result.elapsed < seconds, f"took {result.elapsed:.1f}s: stdout={result.stdout!r}, stderr={result.stderr!r}"


@then(parsers.parse('stdout is JSON whose "{key}" is {value:d}'))
def stdout_json_field_is_number(result, key, value):
    assert json.loads(result.stdout)[key] == value, result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" names the transcript'))
def stdout_json_field_names_transcript(workspace, result, key):
    assert str(transcript_path(workspace)) in json.loads(result.stdout)[key], result.stdout


@then(parsers.parse('stdout is JSON whose "{key}" names the subagent transcript'))
def stdout_json_field_names_subagent_transcript(workspace, result, key):
    assert str(subagent_transcript_path(workspace)) in json.loads(result.stdout)[key], result.stdout


def recorded(workspace, environment, branch):
    """Gives the one record of the measures of the change of branch, which aoni keeps in the git common directory."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    records = [json.loads(path.read_text()) for path in sorted((Path(common) / "aoni" / "statistics").glob("*.json"))]
    of_change = [record for record in records if record.get("change") == branch]
    assert len(of_change) == 1, records
    return of_change[0]


@then(parsers.re(r'the measures recorded for the change "(?P<branch>[^"]+)" hold ' + USAGE))
def recorded_tokens(workspace, environment, branch, input, creation, read, output):
    want = {"input": int(input), "cache-creation": int(creation), "cache-read": int(read), "output": int(output)}
    record = recorded(workspace, environment, branch)
    assert record.get("tokens") == want, record


@then(parsers.parse('the measures recorded for the change "{branch}" hold no tokens'))
def recorded_no_tokens(workspace, environment, branch):
    record = recorded(workspace, environment, branch)
    assert "tokens" not in record, record
