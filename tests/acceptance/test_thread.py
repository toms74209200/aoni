import json
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT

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

COMMENT_FLAWS = {
    "no file": {**COMMENT, "at": {key: value for key, value in COMMENT["at"].items() if key != "file"}},
    "no side": {**COMMENT, "at": {key: value for key, value in COMMENT["at"].items() if key != "side"}},
    "a side other than old and new": {**COMMENT, "at": {**COMMENT["at"], "side": "both"}},
    "a first line of 0": {**COMMENT, "at": {**COMMENT["at"], "start": 0}},
    "a last line before the first": {**COMMENT, "at": {**COMMENT["at"], "start": 2, "end": 1}},
    "an unknown key in its position": {**COMMENT, "at": {**COMMENT["at"], "column": 1}},
    "an empty answer": {**COMMENT, "answer": ""},
    "thread 1 beside its position": {**COMMENT, "thread": 1},
}

REPLY_FLAWS = {
    "no stance": json.dumps({"grounds": REPLIES["agree"]["grounds"]}),
    "no grounds": json.dumps({"stance": "agree"}),
    "empty grounds": json.dumps({"stance": "agree", "grounds": ""}),
    "the stance understood": json.dumps({"stance": "understood", "grounds": REPLIES["agree"]["grounds"]}),
    "the stance resolve": json.dumps({"stance": "resolve", "grounds": REPLIES["agree"]["grounds"]}),
    "a choice to resolve": json.dumps({**REPLIES["agree"], "choice": "resolve"}),
    "input that is not JSON": "\n".join(f"{key}: {value}" for key, value in REPLIES["agree"].items()),
}


def run_aoni(aoni_binary, workspace, environment, arguments, given):
    return subprocess.run(
        [str(aoni_binary), *arguments],
        cwd=workspace,
        env=environment,
        input=given,
        capture_output=True,
        text=True,
    )


def in_thread(record, thread):
    return {**record, "thread": thread}


def open_threads(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["next"], None)
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout)["threads"]


def thread_of(comment, thread, *replies):
    return {"id": thread, "at": comment["at"], "entries": [{"answer": comment["answer"]}, *replies]}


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


@given(parsers.parse("the human's answer in thread {thread:d} has been recorded"))
def answer_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(in_thread(HUMAN_ANSWER, thread)))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the human's resolution of thread {thread:d} has been recorded"))
def resolution_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(in_thread(RESOLUTION, thread)))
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
    parsers.parse('the agent runs "aoni {arguments}" with the human\'s answer in thread {thread:d}'),
    target_fixture="result",
)
def run_with_answer_in_thread(aoni_binary, workspace, environment, arguments, thread):
    return run_aoni(aoni_binary, workspace, environment, arguments.split(), json.dumps(in_thread(HUMAN_ANSWER, thread)))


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


@then('"aoni next" lists no open thread')
def next_lists_no_open_thread(aoni_binary, workspace, environment):
    threads = open_threads(aoni_binary, workspace, environment)
    assert threads == [], threads
