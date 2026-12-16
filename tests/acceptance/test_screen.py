import json
import os
import re
import shlex
import signal
import subprocess
import sys
from datetime import datetime, timezone

import pytest
from pytest_bdd import given, parsers, scenarios, then

from conftest import (
    AGREED_DECISIONS,
    ANSWER,
    FINDINGS,
    QUESTION,
    REPO_ROOT,
    commit,
    pull_request,
    tree_of,
    write_fake_gh,
)

scenarios(str(REPO_ROOT / "features" / "screen.feature"))

FAKE_SCREEN = REPO_ROOT / "tests" / "acceptance" / "fake_screen.py"

COMMENT = {
    "answer": "Greet with the name the user gave, not the login name",
    "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 1},
}

OTHER_COMMENT = {
    "answer": "Say hello before the name",
    "at": COMMENT["at"],
}

RANGE_COMMENT = {
    "answer": "Say why the greeting spans two lines",
    "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 2},
}

REPLIES = {
    "agree": {"stance": "agree", "grounds": "Read the name from the first argument and greet with it"},
    "push-back": {
        "stance": "push-back",
        "grounds": "The scope agreed in Scoping greets with the name given as the first argument, which this line does",
    },
}

RESOLUTION = {"answer": "Resolved", "choice": "resolve"}

SCREEN_LINES = {"line 1": 1, "lines 1 to 2": {"start": 1, "end": 2}}

SCREEN_COMMENT = "Greet the user by the name in the first argument"

SCREEN_ANSWER = "The first argument is what I meant"

AGENT_MESSAGE = "I will read the name from the first argument"

NOTES_AT = {"file": ".shampoo/settings.toml", "side": "new", "start": 1, "end": 1}

NOTES_COMMENT = {"answer": "Name the screen by the command that starts it", "at": NOTES_AT}

CLASSIFIED_REPLY = {**REPLIES["agree"], "severity": "must", "shift-right": True}

CORRECTION = {"answer": "Read this as a nit: the name is only shown", "severity": "nit"}

EDITED_NOTE = "Scoping\nscope: Greet the user by the login name"

TASK_WITH_TWO_CASES = {
    **FINDINGS["task"],
    "cases": [*FINDINGS["task"]["cases"], "aoni greets the user with an empty name as with no argument"],
}

SETTINGS_SHAPES = {
    "a header": "[screen]\ncommand = {command}\n",
    "an inline table": "screen = {{ command = {command} }}\n",
}


@pytest.fixture
def screen_processes():
    """The processes that stand for the servers of the screens the fake starts, in the order it starts them."""
    processes = [subprocess.Popen(["sleep", "600"]) for _ in range(3)]
    yield processes
    for process in processes:
        process.kill()
        process.wait()


@pytest.fixture
def screen(tmp_path, screen_processes):
    """The directory of the fake review screen: what it holds, as no screen running, and the calls it has answered."""
    directory = tmp_path / "screen"
    directory.mkdir()
    initial = {
        "running": False,
        "port": 4965,
        "threads": [],
        "version": 0,
        "pid": None,
        "pids": [process.pid for process in screen_processes],
        "earlier": [],
        "ids": 0,
        "messages": 0,
        "failure": "",
        "refusal": "",
        "printed_pid": "",
    }
    (directory / "screen.json").write_text(json.dumps(initial))
    (directory / "calls.json").write_text("[]")
    return directory


def read_screen(screen):
    return json.loads((screen / "screen.json").read_text())


def write_screen(screen, held):
    (screen / "screen.json").write_text(json.dumps(held))


def calls(screen):
    return json.loads((screen / "calls.json").read_text())


def starts(screen):
    return [call for call in calls(screen) if call[0] != "comment"]


def started(screen):
    """The screens the fake has started, oldest first."""
    held = read_screen(screen)
    return [*reversed(held["earlier"]), held]


def is_note(thread):
    """A note: a comment aoni preloads from the ledger, its first message aoni's."""
    return thread["messages"][0].get("author") == "aoni"


def discussion(held):
    """The threads the screen holds, the notes passed over."""
    return [thread for thread in held["threads"] if not is_note(thread)]


def note(heading, fields):
    """The body of a note: its heading, then a line "<key>: <value>" for each field and each item of a list."""
    lines = [heading]
    for key, value in fields:
        lines += [f"{key}: {item}" for item in (value if isinstance(value, list) else [value])]
    return "\n".join(lines)


SCOPING_NOTE = note("Scoping", [(key, AGREED_DECISIONS[key]) for key in ("scope", "done_when", "approach", "commit_plan")])

ASKING_NOTE = note(
    "Asking",
    [*((key, QUESTION[key]) for key in ("decision", "alternatives", "tradeoffs")), ("answer", ANSWER["answer"])],
)


def finding_note(severity, resolution):
    fields = [(key, value) for key, value in FINDINGS[severity].items() if key != "severity"]
    return note(f"AgentReview {severity}, {resolution}", fields)


def notes(screen):
    """The notes the screen shows, each as its place, its author and its body."""
    return [
        (
            thread["filePath"],
            thread["position"]["side"],
            span(thread["position"]["line"]),
            [(message.get("author"), message["body"]) for message in thread["messages"]],
        )
        for thread in read_screen(screen)["threads"]
        if is_note(thread)
    ]


def notes_of(*bodies):
    return [(NOTES_AT["file"], NOTES_AT["side"], {"start": 1, "end": 1}, [("aoni", body)]) for body in bodies]


def written(screen):
    """The threads the screen shows, the notes passed over, each message with its author."""
    return [
        (
            thread["filePath"],
            thread["position"]["side"],
            span(thread["position"]["line"]),
            [(message.get("author"), message["body"]) for message in thread["messages"]],
        )
        for thread in discussion(read_screen(screen))
    ]


def process_of(screen_processes, pid):
    (process,) = [process for process in screen_processes if process.pid == pid]
    return process


ORDINALS = {"first": 0, "second": 1}


def span(line):
    """The first and last lines of a "line" of difit, a single line n being n to n."""
    return line if isinstance(line, dict) else {"start": line, "end": line}


def shown(screen):
    """What the screen shows, each thread as its place and its messages, each told the agent's or not."""
    return [
        (
            thread["filePath"],
            thread["position"]["side"],
            span(thread["position"]["line"]),
            [(message.get("author") == "agent", message["body"]) for message in thread["messages"]],
        )
        for thread in discussion(read_screen(screen))
    ]


def now():
    """The time as difit stamps it."""
    return datetime.now(timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")


def message_in_screen(held, body, author=None):
    """A message written in the browser now: with no author unless one is given."""
    held["messages"] += 1
    written_at = now()
    written = {"id": f"m{held['messages']}", "body": body, "createdAt": written_at, "updatedAt": written_at}
    return {**written, "author": author} if author else written


def open_in_screen(screen, line, body, author=None):
    held = read_screen(screen)
    held["ids"] += 1
    message = message_in_screen(held, body, author)
    held["threads"].append(
        {
            "id": f"t{held['ids']}",
            "filePath": "greeting.txt",
            "position": {"side": "new", "line": line},
            "messages": [message],
            "createdAt": message["createdAt"],
            "updatedAt": message["updatedAt"],
        }
    )
    held["version"] += 1
    write_screen(screen, held)


def write_under(held, written_in, body, author=None):
    message = message_in_screen(held, body, author)
    written_in["messages"].append(message)
    written_in["updatedAt"] = message["updatedAt"]
    held["version"] += 1


def write_in_screen(screen, thread, body, author=None):
    held = read_screen(screen)
    write_under(held, discussion(held)[thread - 1], body, author)
    write_screen(screen, held)


def run_aoni(aoni_binary, workspace, environment, arguments, stdin):
    return subprocess.run(
        [str(aoni_binary), *arguments],
        cwd=workspace,
        env=environment,
        input=stdin,
        capture_output=True,
        text=True,
    )


def next_output(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["next"], None)
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout)


def open_threads(aoni_binary, workspace, environment):
    return next_output(aoni_binary, workspace, environment)["threads"]


def thread_of(comment, thread, *entries):
    return {"id": thread, "at": comment["at"], "entries": [{"answer": comment["answer"]}, *entries]}


def commit_settings(workspace, environment, content):
    path = workspace / ".shampoo" / "settings.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content)
    for args in (
        ["add", "--", str(path)],
        ["commit", "-q", "-m", "Add the settings"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


def screen_command(screen):
    return " ".join(shlex.quote(str(part)) for part in (sys.executable, FAKE_SCREEN, screen))


@given("a review screen set in the settings committed on the branch")
def screen_set(workspace, environment, screen):
    commit_settings(workspace, environment, SETTINGS_SHAPES["a header"].format(command=json.dumps(screen_command(screen))))


@given("a review screen and a budget of no charged review set in the settings committed on the branch")
def screen_and_review_budget_set(workspace, environment, screen):
    command = json.dumps(screen_command(screen))
    commit_settings(
        workspace,
        environment,
        SETTINGS_SHAPES["a header"].format(command=command) + "[state-machine.review]\nmax-failed-attempts = 0\n",
    )


@given(parsers.parse("a review screen set in the settings as {shape} committed on the branch"))
def screen_set_as(workspace, environment, screen, shape):
    commit_settings(workspace, environment, SETTINGS_SHAPES[shape].format(command=json.dumps(screen_command(screen))))


@given("the human's comment on a line has been recorded")
def comment_recorded(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(COMMENT))
    assert result.returncode == 0, result.stderr


@given("the human's other comment on the same line has been recorded")
def other_comment_recorded(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(OTHER_COMMENT))
    assert result.returncode == 0, result.stderr


@given("the human's comment on lines 1 to 2 has been recorded")
def range_comment_recorded(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(RANGE_COMMENT))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the agent's reply to thread {thread:d} that takes the stance {stance} has been recorded"))
def reply_recorded(aoni_binary, workspace, environment, thread, stance):
    result = run_aoni(
        aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(REPLIES[stance])
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the human's resolution of thread {thread:d} has been recorded"))
def resolution_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps({**RESOLUTION, "thread": thread}))
    assert result.returncode == 0, result.stderr


@given("the review screen fails to start")
def screen_fails(screen):
    held = read_screen(screen)
    write_screen(screen, {**held, "failure": "Error: difit could not start a server"})


@given(parsers.parse("the review screen starts with the pid {pid}"))
def screen_starts_with_pid(screen, pid):
    """The fake prints pid, a JSON value, as the "pid" of the screens it starts."""
    held = read_screen(screen)
    write_screen(screen, {**held, "printed_pid": pid})


@given("the review screen refuses comments")
def screen_refuses(screen):
    held = read_screen(screen)
    write_screen(screen, {**held, "refusal": "Error: difit could not add the comments"})


@given("the review screen has been opened")
@given("the review screen has been synced")
def screen_run(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["screen"], None)
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the human has commented on {lines} in the review screen"))
def commented_in_screen(screen, lines):
    open_in_screen(screen, SCREEN_LINES[lines], SCREEN_COMMENT)


@given(parsers.parse("the human has answered in thread {thread:d} in the review screen"))
def answered_in_screen(screen, thread):
    write_in_screen(screen, thread, SCREEN_ANSWER)


@given(parsers.parse('the human has written "{body}" in thread {thread:d} in the review screen'))
def wrote_in_screen(screen, body, thread):
    write_in_screen(screen, thread, body)


@given(parsers.parse("the human has removed thread {thread:d} in the review screen"))
def removed_in_screen(screen, thread):
    held = read_screen(screen)
    held["threads"].remove(discussion(held)[thread - 1])
    held["version"] += 1
    write_screen(screen, held)


@given(parsers.parse("the agent has written in thread {thread:d} in the review screen"))
def agent_wrote_in_screen(screen, thread):
    write_in_screen(screen, thread, AGENT_MESSAGE, author="agent")


@given("the agent has opened a thread on line 1 in the review screen")
def agent_opened_in_screen(screen):
    open_in_screen(screen, 1, AGENT_MESSAGE, author="agent")


@given("the review screen has stopped")
def screen_stopped(screen):
    held = read_screen(screen)
    write_screen(screen, {**held, "running": False})


@given("another review screen answers on the port of the review screen")
def port_taken(screen):
    """The port of the stopped screen answers again, as when another screen has taken it."""
    held = read_screen(screen)
    write_screen(screen, {**held, "running": True})


@given("the review screen cannot be stopped")
def screen_unstoppable(screen, screen_processes):
    """The process of the screen has gone while the screen still answers on its port, so it cannot be signalled."""
    process = process_of(screen_processes, read_screen(screen)["pid"])
    process.kill()
    process.wait()


@then("the review screen has not been run")
def screen_not_run(screen):
    assert calls(screen) == []


@then(parsers.re(r"the review screen has been started (?P<times>once|twice)"))
def screen_started(screen, times):
    assert len(starts(screen)) == {"once": 1, "twice": 2}[times], calls(screen)


@then('the review screen has been started in the background on the "change" of "aoni next"')
def screen_started_on_change(aoni_binary, workspace, environment, screen):
    change = next_output(aoni_binary, workspace, environment)["change"]
    (start,) = starts(screen)
    target, compared, flag = start[:3]
    assert flag == "--background", start
    assert tree_of(workspace, environment, target) == change["to"], start
    assert tree_of(workspace, environment, compared) == change["from"], start


@then("the review screen shows no thread")
def screen_shows_no_thread(screen):
    assert shown(screen) == []


@then("the review screen shows only the human's comment and the reply that takes the stance push-back")
def screen_shows_comment_and_reply(screen):
    reply = REPLIES["push-back"]
    assert shown(screen) == [
        (
            COMMENT["at"]["file"],
            COMMENT["at"]["side"],
            {"start": COMMENT["at"]["start"], "end": COMMENT["at"]["end"]},
            [(False, COMMENT["answer"]), (True, f"{reply['stance']}: {reply['grounds']}")],
        )
    ], read_screen(screen)


@then("the review screen shows only the human's comment")
def screen_shows_comment(screen):
    assert shown(screen) == [
        (
            COMMENT["at"]["file"],
            COMMENT["at"]["side"],
            {"start": COMMENT["at"]["start"], "end": COMMENT["at"]["end"]},
            [(False, COMMENT["answer"])],
        )
    ], read_screen(screen)


@then("the review screen shows only the comment on line 1 in the review screen")
def screen_shows_screen_comment(screen):
    assert shown(screen) == [("greeting.txt", "new", {"start": 1, "end": 1}, [(False, SCREEN_COMMENT)])], read_screen(screen)


@then(
    parsers.parse(
        "the review screen shows the human's comment with the reply that takes the stance push-back, "
        "and the other comment on the same line with {later}"
    )
)
def screen_shows_two_threads_at_one_place(screen, later):
    reply = REPLIES["push-back"]
    following = {
        "the reply that takes the stance agree": (True, f"{REPLIES['agree']['stance']}: {REPLIES['agree']['grounds']}"),
        "the answer in the review screen": (False, SCREEN_ANSWER),
    }[later]
    line = {"start": COMMENT["at"]["start"], "end": COMMENT["at"]["end"]}
    assert shown(screen) == [
        (
            COMMENT["at"]["file"],
            COMMENT["at"]["side"],
            line,
            [(False, COMMENT["answer"]), (True, f"{reply['stance']}: {reply['grounds']}")],
        ),
        (OTHER_COMMENT["at"]["file"], OTHER_COMMENT["at"]["side"], line, [(False, OTHER_COMMENT["answer"]), following]),
    ], read_screen(screen)


@then(
    "the review screen shows the human's comment with the reply that takes the stance push-back, "
    "and the human's comment on lines 1 to 2 alone"
)
def screen_shows_comment_with_reply_and_range_comment(screen):
    reply = REPLIES["push-back"]
    assert shown(screen) == [
        (
            COMMENT["at"]["file"],
            COMMENT["at"]["side"],
            {"start": COMMENT["at"]["start"], "end": COMMENT["at"]["end"]},
            [(False, COMMENT["answer"]), (True, f"{reply['stance']}: {reply['grounds']}")],
        ),
        (
            RANGE_COMMENT["at"]["file"],
            RANGE_COMMENT["at"]["side"],
            {"start": RANGE_COMMENT["at"]["start"], "end": RANGE_COMMENT["at"]["end"]},
            [(False, RANGE_COMMENT["answer"])],
        ),
    ], read_screen(screen)


@then(parsers.parse("the {ordinal} review screen has been told to stop"))
def screen_told_to_stop(screen, screen_processes, ordinal):
    process = process_of(screen_processes, started(screen)[ORDINALS[ordinal]]["pid"])
    assert process.wait(timeout=10) == -signal.SIGTERM


@then(parsers.parse("the {ordinal} review screen has not been told to stop"))
def screen_not_told_to_stop(screen, screen_processes, ordinal):
    process = process_of(screen_processes, started(screen)[ORDINALS[ordinal]]["pid"])
    with pytest.raises(subprocess.TimeoutExpired):
        process.wait(timeout=1)


@then(parsers.parse("stderr names the URL of the {ordinal} review screen"))
def stderr_names_screen_url(result, screen, ordinal):
    url = f"http://localhost:{started(screen)[ORDINALS[ordinal]]['port']}"
    assert re.search(rf"{re.escape(url)}\b", result.stderr), result.stderr


@then(parsers.parse("stderr does not name the URL of the {ordinal} review screen"))
def stderr_does_not_name_screen_url(result, screen, ordinal):
    url = f"http://localhost:{started(screen)[ORDINALS[ordinal]]['port']}"
    assert not re.search(rf"{re.escape(url)}\b", result.stderr), result.stderr


@given('"aoni next" has been run', target_fixture="earlier_next")
def next_run(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["next"], None)
    assert result.returncode == 0, result.stderr
    return result


@then(parsers.parse('the earlier "aoni next" named the URL of the {ordinal} review screen'))
def earlier_next_named_screen_url(earlier_next, screen, ordinal):
    url = f"http://localhost:{started(screen)[ORDINALS[ordinal]]['port']}"
    assert re.search(rf"{re.escape(url)}\b", earlier_next.stderr), earlier_next.stderr


@given(parsers.parse('the pull request of the branch "{branch}" has been merged'))
def pull_request_merged(fake_gh, workspace, environment, branch):
    write_fake_gh(fake_gh, [pull_request(branch, "MERGED", [commit(workspace, environment)])])


@then(parsers.parse("stderr names the process of the {ordinal} review screen"))
def stderr_names_screen_process(result, screen, ordinal):
    pid = started(screen)[ORDINALS[ordinal]]["pid"]
    assert re.search(rf"\b{pid}\b", result.stderr), result.stderr


@then(parsers.parse('stderr names "{body}" as not held by the review screen'))
def stderr_names_message_not_held(result, screen, body):
    url = f"http://localhost:{read_screen(screen)['port']}"
    lines = [
        line
        for line in result.stderr.splitlines()
        if body in line and re.search(rf"{re.escape(url)}\b", line) and "is not in the new review screen" in line
    ]
    assert lines, result.stderr


@then(parsers.parse("stderr names thread {thread:d}"))
def stderr_names_thread(result, thread):
    assert re.search(rf"\bthread {thread}\b", result.stderr, re.IGNORECASE), result.stderr


@then("stderr names the command of the review screen")
def stderr_names_screen_command(result, screen):
    assert screen_command(screen) in result.stderr, result.stderr


@then('stdout is JSON whose "url" is the URL of the review screen')
def stdout_url_of_screen(result, screen):
    assert json.loads(result.stdout) == {"url": f"http://localhost:{read_screen(screen)['port']}"}, result.stdout


@then(parsers.parse('"aoni next" lists thread {thread:d} open with the human\'s comment alone'))
def next_lists_comment_alone(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread)], threads


@then(parsers.parse('"aoni next" lists thread {thread:d} open with the comment on {lines} in the review screen alone'))
def next_lists_screen_comment_alone(aoni_binary, workspace, environment, thread, lines):
    comment = {"answer": SCREEN_COMMENT, "at": {"file": "greeting.txt", "side": "new", **span(SCREEN_LINES[lines])}}
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(comment, thread)], threads


@then(
    parsers.parse(
        '"aoni next" lists thread {thread:d} open with the human\'s comment and the reply that takes the stance {stance}'
    )
)
def next_lists_comment_and_reply(aoni_binary, workspace, environment, thread, stance):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread, REPLIES[stance])], threads


@then(
    parsers.parse(
        '"aoni next" lists thread {thread:d} open with the human\'s comment, '
        "the reply that takes the stance {stance} and the answer in the review screen"
    )
)
def next_lists_comment_reply_and_screen_answer(aoni_binary, workspace, environment, thread, stance):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread, REPLIES[stance], {"answer": SCREEN_ANSWER})], threads


@then(
    parsers.parse(
        '"aoni next" lists thread {thread:d} open with the human\'s comment on lines 1 to 2 '
        "and the answer in the review screen"
    )
)
def next_lists_range_comment_and_screen_answer(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(RANGE_COMMENT, thread, {"answer": SCREEN_ANSWER})], threads


@then('"aoni next" lists no open thread')
def next_lists_no_open_thread(aoni_binary, workspace, environment):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [], threads


@then(
    '"aoni next" lists two open threads: thread 1 with the human\'s comment and the reply that takes the stance '
    "push-back, and thread 2 with the other comment on the same line and the answer in the review screen"
)
def next_lists_two_threads_at_one_place(aoni_binary, workspace, environment):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [
        thread_of(COMMENT, 1, REPLIES["push-back"]),
        thread_of(OTHER_COMMENT, 2, {"answer": SCREEN_ANSWER}),
    ], threads


@given("the question has been answered")
def question_answered(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(ANSWER))
    assert result.returncode == 0, result.stderr


@given("the human's comment on the line of the notes has been recorded")
def notes_comment_recorded(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(NOTES_COMMENT))
    assert result.returncode == 0, result.stderr


@given(
    parsers.parse(
        "the agent's reply to thread {thread:d} that reads it as must and marks it shift right has been recorded"
    )
)
def classified_reply_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(
        aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(CLASSIFIED_REPLY)
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the human's answer in thread {thread:d} that reads it as nit has been recorded"))
def correction_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps({**CORRECTION, "thread": thread}))
    assert result.returncode == 0, result.stderr


@given(parsers.parse('the human has written "{body}" under the note of the decisions of Scoping in the review screen'))
def wrote_under_note(screen, body):
    held = read_screen(screen)
    (scoping,) = [thread for thread in held["threads"] if is_note(thread) and thread["messages"][0]["body"] == SCOPING_NOTE]
    write_under(held, scoping, body)
    write_screen(screen, held)


def scoping_note_in(held):
    (scoping,) = [thread for thread in held["threads"] if is_note(thread) and thread["messages"][0]["body"] == SCOPING_NOTE]
    return scoping


@given("the human has edited the note of the decisions of Scoping in the review screen")
def edited_note(screen):
    held = read_screen(screen)
    scoping = scoping_note_in(held)
    edited_at = now()
    scoping["messages"][0] = {**scoping["messages"][0], "body": EDITED_NOTE, "updatedAt": edited_at}
    scoping["updatedAt"] = edited_at
    held["version"] += 1
    write_screen(screen, held)


@given("the human has removed the note of the decisions of Scoping in the review screen")
def removed_note(screen):
    held = read_screen(screen)
    held["threads"].remove(scoping_note_in(held))
    held["version"] += 1
    write_screen(screen, held)


@then("the review screen shows only the note of the decisions of Scoping")
def screen_shows_scoping_note(screen):
    assert notes(screen) == notes_of(SCOPING_NOTE), read_screen(screen)


@then("the review screen shows only the notes of the decisions of Scoping and of the answered question")
def screen_shows_scoping_and_asking_notes(screen):
    assert notes(screen) == notes_of(SCOPING_NOTE, ASKING_NOTE), read_screen(screen)
    assert shown(screen) == [], read_screen(screen)


@then(
    "the review screen shows only the notes of the decisions of Scoping, "
    "of the imo finding declined and of the nit finding accepted"
)
def screen_shows_scoping_and_finding_notes(screen):
    expected = notes_of(SCOPING_NOTE, finding_note("imo", "declined"), finding_note("nit", "accepted"))
    assert notes(screen) == expected, read_screen(screen)
    assert shown(screen) == [], read_screen(screen)


@then(
    "the review screen shows the note of the decisions of Scoping, "
    "and the comment on the line of the notes with the reply that takes the stance push-back"
)
def screen_shows_note_and_thread_on_its_line(screen):
    reply = REPLIES["push-back"]
    assert notes(screen) == notes_of(SCOPING_NOTE), read_screen(screen)
    assert written(screen) == [
        (
            NOTES_AT["file"],
            NOTES_AT["side"],
            {"start": 1, "end": 1},
            [("human", NOTES_COMMENT["answer"]), ("agent", f"{reply['stance']}: {reply['grounds']}")],
        )
    ], read_screen(screen)


@then(
    parsers.parse(
        "the review screen shows only the human's comment, the reply that reads it as must with its body unchanged, "
        "{classifications}"
    )
)
def screen_shows_classified_thread(screen, classifications):
    messages = {
        'and the message of aoni "read as must, shift right"': [("aoni", "read as must, shift right")],
        'the message of aoni "read as must, shift right" and the message of aoni "read as nit"': [
            ("aoni", "read as must, shift right"),
            ("aoni", "read as nit"),
        ],
    }[classifications]
    assert written(screen) == [
        (
            COMMENT["at"]["file"],
            COMMENT["at"]["side"],
            {"start": COMMENT["at"]["start"], "end": COMMENT["at"]["end"]},
            [
                ("human", COMMENT["answer"]),
                ("agent", f"{CLASSIFIED_REPLY['stance']}: {CLASSIFIED_REPLY['grounds']}"),
                *messages,
            ],
        )
    ], read_screen(screen)


@then(parsers.parse('"aoni next" lists thread {thread:d} open with the human\'s comment and the answer in the review screen'))
def next_lists_comment_and_screen_answer(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread, {"answer": SCREEN_ANSWER})], threads


@then(
    parsers.parse(
        '"aoni next" lists thread {thread:d} open with the human\'s comment and the reply that reads it as must alone'
    )
)
def next_lists_comment_and_classified_reply(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [
        {**thread_of(COMMENT, thread, CLASSIFIED_REPLY), "severity": "must", "shift-right": True}
    ], threads


@given("the review has found a task finding with two cases")
def review_found_task_with_two_cases(aoni_binary, workspace, environment):
    review = {"findings": [TASK_WITH_TWO_CASES]}
    result = run_aoni(aoni_binary, workspace, environment, ["review"], json.dumps(review))
    assert result.returncode == 0, result.stderr


@then("the review screen shows only the notes of the decisions of Scoping and of the task finding with two cases accepted")
def screen_shows_scoping_and_task_notes(screen):
    task = note(
        "AgentReview task, accepted",
        [("title", TASK_WITH_TWO_CASES["title"]), ("cases", TASK_WITH_TWO_CASES["cases"])],
    )
    assert notes(screen) == notes_of(SCOPING_NOTE, task), read_screen(screen)
    assert shown(screen) == [], read_screen(screen)


@then("the review screen shows only the notes of the decisions of Scoping and of the nit finding accepted")
def screen_shows_scoping_and_nit_notes(screen):
    assert notes(screen) == notes_of(SCOPING_NOTE, finding_note("nit", "accepted")), read_screen(screen)
    assert shown(screen) == [], read_screen(screen)


REMOVALS = {
    "emptied": lambda path: path.write_text(""),
    "deleted": lambda path: path.unlink(),
}


@given(
    parsers.re(r'(?P<files>"[^"]+"(?: and "[^"]+")*) (?P<removed>emptied|deleted) and committed on the branch')
)
def files_removed_and_committed(workspace, environment, files, removed):
    names = re.findall(r'"([^"]+)"', files)
    for name in names:
        REMOVALS[removed](workspace / name)
    for args in (
        ["add", "-A", "--", *names],
        ["commit", "-q", "-m", f"Remove the lines of {' and '.join(names)}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse('the binary file "{name}" added and committed on the branch'))
def binary_file_added_and_committed(workspace, environment, name):
    (workspace / name).write_bytes(b"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
    for args in (
        ["add", "--", name],
        ["commit", "-q", "-m", f"Add {name}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@then(
    parsers.parse(
        'the review screen shows only the note of the decisions of Scoping on line 1 of the {side} side of "{file}"'
    )
)
def screen_shows_scoping_note_on_side(screen, side, file):
    assert notes(screen) == [(file, side, {"start": 1, "end": 1}, [("aoni", SCOPING_NOTE)])], read_screen(screen)
    assert shown(screen) == [], read_screen(screen)


@then(parsers.parse('the review screen shows no note on "{file}"'))
def screen_shows_no_note_on(screen, file):
    assert [place for place in notes(screen) if place[0] == file] == [], read_screen(screen)


@then("the review screen shows no note")
def screen_shows_no_note(screen):
    assert notes(screen) == [], read_screen(screen)


@then("stderr holds the note of the decisions of Scoping")
def stderr_holds_scoping_note(result):
    assert SCOPING_NOTE in result.stderr, result.stderr


THREE_LINES = ["first", "second", "third"]

RENAME_CHANGES = {
    "added": [*THREE_LINES, "fourth"],
    "removed": THREE_LINES[:-1],
}


@given(
    parsers.parse('a git repository with "{name}" of three lines committed on the branch "{branch}"'),
    target_fixture="environment",
)
def git_repository_with_three_lines(workspace, name, branch):
    environment = {
        **os.environ,
        "GIT_AUTHOR_NAME": "aoni",
        "GIT_AUTHOR_EMAIL": "aoni@example.com",
        "GIT_COMMITTER_NAME": "aoni",
        "GIT_COMMITTER_EMAIL": "aoni@example.com",
    }
    (workspace / name).write_text("".join(f"{line}\n" for line in THREE_LINES))
    for args in (
        ["init", "-q", "-b", branch],
        ["add", "-A"],
        ["commit", "-q", "-m", "Initial commit"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    return environment


@given(parsers.parse('"{name}" renamed to "{renamed}" and committed on the branch'))
def file_renamed_and_committed(workspace, environment, name, renamed):
    for args in (
        ["mv", "--", name, renamed],
        ["commit", "-q", "-m", f"Rename {name} to {renamed}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse('"{name}" renamed to "{renamed}" with a line {changed} and committed on the branch'))
def file_renamed_with_change_and_committed(workspace, environment, name, renamed, changed):
    subprocess.run(["git", "mv", "--", name, renamed], cwd=workspace, env=environment, check=True, capture_output=True)
    (workspace / renamed).write_text("".join(f"{line}\n" for line in RENAME_CHANGES[changed]))
    for args in (
        ["add", "--", renamed],
        ["commit", "-q", "-m", f"Rename {name} to {renamed} with a line {changed}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
