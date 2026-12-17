import json
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT, WHITE_SPACE

scenarios(str(REPO_ROOT / "features" / "thread.feature"))

COMMENT = {
    "answer": "Greet with the name the user gave, not the login name",
    "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 1},
}

OTHER_COMMENT = {
    "answer": "Say why the old greeting goes",
    "at": {"file": "greeting.txt", "side": "old", "start": 1, "end": 1},
}

REPLIES = {
    "agree": {"stance": "agree", "grounds": "Read the name from the first argument and greet with it"},
    "push-back": {
        "stance": "push-back",
        "grounds": "The scope agreed in Scoping greets with the name given as the first argument, which this line does",
    },
    "ask": {"stance": "ask", "grounds": "Which name is meant here: the first argument or the login name?"},
}

HUMAN_ANSWER = {"answer": "The first argument is what I meant"}

RESOLUTION = {"answer": "Resolved", "choice": "resolve"}

SEVERITY_STANCES = {"must": "agree", "nit": "agree"}

SHIFT_RIGHT_REPLY = {
    "stance": "push-back",
    "grounds": "No decision recorded in Scoping says which name to greet with, so this line follows the first argument",
    "shift-right": True,
}

COMMENT_FLAWS = {
    "no file": {**COMMENT, "at": {key: value for key, value in COMMENT["at"].items() if key != "file"}},
    "no side": {**COMMENT, "at": {key: value for key, value in COMMENT["at"].items() if key != "side"}},
    "a side other than old and new": {**COMMENT, "at": {**COMMENT["at"], "side": "both"}},
    "a first line of 0": {**COMMENT, "at": {**COMMENT["at"], "start": 0}},
    "a last line before the first": {**COMMENT, "at": {**COMMENT["at"], "start": 2, "end": 1}},
    "an unknown key in its position": {**COMMENT, "at": {**COMMENT["at"], "column": 1}},
    "an empty answer": {**COMMENT, "answer": ""},
    "an answer of only white space": {**COMMENT, "answer": WHITE_SPACE},
    "thread 1 beside its position": {**COMMENT, "thread": 1},
    "a severity": {**COMMENT, "severity": "must"},
    "a shift right": {**COMMENT, "shift-right": True},
    "a policy": {**COMMENT, "policy": "tests"},
}

REPLY_FLAWS = {
    "no stance": json.dumps({"grounds": REPLIES["agree"]["grounds"]}),
    "no grounds": json.dumps({"stance": "agree"}),
    "empty grounds": json.dumps({"stance": "agree", "grounds": ""}),
    "grounds of only white space": json.dumps({"stance": "agree", "grounds": WHITE_SPACE}),
    "the stance understood": json.dumps({"stance": "understood", "grounds": REPLIES["agree"]["grounds"]}),
    "the stance resolve": json.dumps({"stance": "resolve", "grounds": REPLIES["agree"]["grounds"]}),
    "a choice to resolve": json.dumps({**REPLIES["agree"], "choice": "resolve"}),
    "input that is not JSON": "\n".join(f"{key}: {value}" for key, value in REPLIES["agree"].items()),
    "the severity blocker": json.dumps({**REPLIES["push-back"], "severity": "blocker"}),
    "a shift right that is not true or false": json.dumps({**REPLIES["push-back"], "shift-right": "yes"}),
    "a policy with no severity": json.dumps({**REPLIES["agree"], "policy": "tests"}),
    "a policy beside the severity nit": json.dumps({**REPLIES["agree"], "severity": "nit", "policy": "tests"}),
    "an empty policy": json.dumps({**REPLIES["agree"], "severity": "must", "policy": ""}),
}

ANSWER_FLAWS = {
    "the severity blocker": {**HUMAN_ANSWER, "severity": "blocker"},
    "a shift right that is not true or false": {**HUMAN_ANSWER, "shift-right": "yes"},
    "an answer of only white space": {**HUMAN_ANSWER, "answer": WHITE_SPACE},
    "a policy beside the severity imo": {**HUMAN_ANSWER, "severity": "imo", "policy": "tests"},
}

RESOLUTION_FLAWS = {
    "a shift right that is not true or false": {**RESOLUTION, "shift-right": "yes"},
    "an answer of only white space": {**RESOLUTION, "answer": WHITE_SPACE},
    "a policy with no severity": {**RESOLUTION, "policy": "tests"},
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


def in_thread(record, thread):
    return {**record, "thread": thread}


def open_threads(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["next"], None)
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout)["threads"]


def reply_reading(severity):
    """The agent's reply that reads the thread as severity, agreeing to fix a must or a nit and pushing back otherwise."""
    return {**REPLIES[SEVERITY_STANCES.get(severity, "push-back")], "severity": severity}


def open_thread(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert [listed["id"] for listed in threads] == [thread], threads
    return threads[0]


def thread_of(comment, thread, *replies):
    return {"id": thread, "at": comment["at"], "entries": [{"answer": comment["answer"]}, *replies]}


def tasks_to_file(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["next"], None)
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout).get("tasks", [])


@given("the human's comment on a line has been recorded")
def comment_recorded(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(COMMENT))
    assert result.returncode == 0, result.stderr


@given("the human's comment on another line has been recorded")
def other_comment_recorded(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(OTHER_COMMENT))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the agent's reply to thread {thread:d} that takes the stance {stance} has been recorded"))
def reply_recorded(aoni_binary, workspace, environment, thread, stance):
    result = run_aoni(
        aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(REPLIES[stance])
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the agent's reply to thread {thread:d} that reads it as {severity} has been recorded"))
def reply_reading_recorded(aoni_binary, workspace, environment, thread, severity):
    result = run_aoni(
        aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(reply_reading(severity))
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the agent's agreeing reply to thread {thread:d} that reads it as {severity} has been recorded"))
def agreeing_reply_reading_recorded(aoni_binary, workspace, environment, thread, severity):
    reply = {**REPLIES["agree"], "severity": severity}
    result = run_aoni(aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(reply))
    assert result.returncode == 0, result.stderr


@given(parsers.parse('the agent\'s reply to thread {thread:d} of must that names the policy "{policy}" has been recorded'))
def reply_naming_policy_recorded(aoni_binary, workspace, environment, thread, policy):
    reply = {**reply_reading("must"), "policy": policy}
    result = run_aoni(aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(reply))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the agent's reply to thread {thread:d} that marks it shift right has been recorded"))
def reply_marking_shift_right_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(
        aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(SHIFT_RIGHT_REPLY)
    )
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the human's answer in thread {thread:d} has been recorded"))
def answer_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(in_thread(HUMAN_ANSWER, thread)))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the human's resolution of thread {thread:d} has been recorded"))
def resolution_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(in_thread(RESOLUTION, thread)))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the task of thread {thread:d} has been filed"))
def task_filed(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["review", "--resolve", str(thread), "accepted"], None)
    assert result.returncode == 0, result.stderr


@when(parsers.parse('the agent runs "aoni {arguments}" with the human\'s comment on a line'), target_fixture="result")
def run_with_comment(aoni_binary, workspace, environment, arguments):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(COMMENT))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the human\'s comment but {flaw}'),
    target_fixture="result",
)
def run_with_flawed_comment(aoni_binary, workspace, environment, arguments, flaw):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(COMMENT_FLAWS[flaw]))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with a reply that takes the stance {stance}'),
    target_fixture="result",
)
def run_with_reply(aoni_binary, workspace, environment, arguments, stance):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(REPLIES[stance]))


@when(parsers.parse('the agent runs "aoni {arguments}" with a reply but {flaw}'), target_fixture="result")
def run_with_flawed_reply(aoni_binary, workspace, environment, arguments, flaw):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), REPLY_FLAWS[flaw])


@when(
    parsers.parse('the agent runs "aoni {arguments}" with a reply that agrees on the grounds "{grounds}"'),
    target_fixture="result",
)
def run_with_acknowledging_reply(aoni_binary, workspace, environment, arguments, grounds):
    reply = {"stance": "agree", "grounds": grounds}
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(reply))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with a reply that reads the thread as {severity}'),
    target_fixture="result",
)
def run_with_reply_reading(aoni_binary, workspace, environment, arguments, severity):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(reply_reading(severity)))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with a reply of must that names the policy "{policy}"'),
    target_fixture="result",
)
def run_with_reply_naming_policy(aoni_binary, workspace, environment, arguments, policy):
    reply = {**reply_reading("must"), "policy": policy}
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(reply))


@when(
    parsers.parse(
        'the agent runs "aoni {arguments}" with the human\'s answer in thread {thread:d} of must that names the policy "{policy}"'
    ),
    target_fixture="result",
)
def run_with_answer_naming_policy(aoni_binary, workspace, environment, arguments, thread, policy):
    answer = in_thread({**HUMAN_ANSWER, "severity": "must", "policy": policy}, thread)
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(answer))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with a reply that marks the thread shift right'),
    target_fixture="result",
)
def run_with_reply_marking_shift_right(aoni_binary, workspace, environment, arguments):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(SHIFT_RIGHT_REPLY))


@when(
    parsers.parse(
        'the agent runs "aoni {arguments}" with the human\'s answer in thread {thread:d} that reads it as {severity}'
    ),
    target_fixture="result",
)
def run_with_answer_reading(aoni_binary, workspace, environment, arguments, thread, severity):
    answer = in_thread({**HUMAN_ANSWER, "severity": severity}, thread)
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(answer))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the human\'s answer in thread {thread:d} that unmarks shift right'),
    target_fixture="result",
)
def run_with_answer_unmarking_shift_right(aoni_binary, workspace, environment, arguments, thread):
    answer = in_thread({**HUMAN_ANSWER, "shift-right": False}, thread)
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(answer))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the human\'s answer in thread {thread:d} but {flaw}'),
    target_fixture="result",
)
def run_with_flawed_answer(aoni_binary, workspace, environment, arguments, thread, flaw):
    answer = in_thread(ANSWER_FLAWS[flaw], thread)
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(answer))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the human\'s answer in thread {thread:d}'),
    target_fixture="result",
)
def run_with_answer_in_thread(aoni_binary, workspace, environment, arguments, thread):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(in_thread(HUMAN_ANSWER, thread)))


@when(
    parsers.parse(
        'the agent runs "aoni {arguments}" with the human\'s resolution of thread {thread:d} that reads it as {severity}'
    ),
    target_fixture="result",
)
def run_with_resolution_reading(aoni_binary, workspace, environment, arguments, thread, severity):
    resolution = in_thread({**RESOLUTION, "severity": severity}, thread)
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(resolution))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the human\'s resolution of thread {thread:d} but {flaw}'),
    target_fixture="result",
)
def run_with_flawed_resolution(aoni_binary, workspace, environment, arguments, thread, flaw):
    resolution = in_thread(RESOLUTION_FLAWS[flaw], thread)
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(resolution))


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the human\'s resolution of thread {thread:d}'),
    target_fixture="result",
)
def run_with_resolution(aoni_binary, workspace, environment, arguments, thread):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(in_thread(RESOLUTION, thread)))


@then(parsers.parse('"aoni next" lists thread {thread:d} open with the human\'s comment alone'))
def next_lists_comment_alone(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread)], threads


@then(parsers.parse('"aoni next" lists thread {thread:d} open with the human\'s comment on another line alone'))
def next_lists_other_comment_alone(aoni_binary, workspace, environment, thread):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(OTHER_COMMENT, thread)], threads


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
        "the reply that takes the stance {stance} and the human's answer"
    )
)
def next_lists_comment_reply_and_answer(aoni_binary, workspace, environment, thread, stance):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread, REPLIES[stance], HUMAN_ANSWER)], threads


@then(
    parsers.parse(
        '"aoni next" lists thread {thread:d} open with the human\'s comment '
        'and the reply that agrees on the grounds "{grounds}"'
    )
)
def next_lists_comment_and_acknowledging_reply(aoni_binary, workspace, environment, thread, grounds):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [thread_of(COMMENT, thread, {"stance": "agree", "grounds": grounds})], threads


@then('"aoni next" lists no open thread')
def next_lists_no_open_thread(aoni_binary, workspace, environment):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [], threads


@then(parsers.parse('"aoni next" lists thread {thread:d} open, read as {severity}'))
def next_lists_thread_read_as(aoni_binary, workspace, environment, thread, severity):
    listed = open_thread(aoni_binary, workspace, environment, thread)
    assert listed.get("severity") == severity, listed


@then(parsers.parse('"aoni next" lists thread {thread:d} open, breaking the policy "{policy}"'))
def next_lists_thread_breaking(aoni_binary, workspace, environment, thread, policy):
    listed = open_thread(aoni_binary, workspace, environment, thread)
    assert listed.get("severity") == "must", listed
    assert listed.get("policy") == policy, listed


@then(parsers.parse('"aoni next" lists thread {thread:d} open, breaking no named policy'))
def next_lists_thread_breaking_no_policy(aoni_binary, workspace, environment, thread):
    listed = open_thread(aoni_binary, workspace, environment, thread)
    assert "policy" not in listed, listed


@then(parsers.parse('"aoni next" lists thread {thread:d} open, marked shift right'))
def next_lists_thread_marked_shift_right(aoni_binary, workspace, environment, thread):
    listed = open_thread(aoni_binary, workspace, environment, thread)
    assert listed.get("shift-right") is True, listed


@then(parsers.parse('"aoni next" lists thread {thread:d} open, not marked shift right'))
def next_lists_thread_not_marked_shift_right(aoni_binary, workspace, environment, thread):
    listed = open_thread(aoni_binary, workspace, environment, thread)
    assert listed.get("shift-right") is False, listed


@then(parsers.parse('"aoni next" lists thread {thread:d} as a task to file'))
def next_lists_task_to_file(aoni_binary, workspace, environment, thread):
    tasks = tasks_to_file(aoni_binary, workspace, environment)
    assert [listed["id"] for listed in tasks] == [thread], tasks
    assert tasks[0]["at"] == COMMENT["at"], tasks
    assert tasks[0]["entries"][0] == {"answer": COMMENT["answer"]}, tasks


@then('"aoni next" lists no task to file')
def next_lists_no_task_to_file(aoni_binary, workspace, environment):
    tasks = tasks_to_file(aoni_binary, workspace, environment)
    assert tasks == [], tasks
