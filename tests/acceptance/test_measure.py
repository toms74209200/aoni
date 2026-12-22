import contextlib
import json
import math
import re
import secrets
import shutil
import subprocess
import time
from datetime import datetime, timezone
from pathlib import Path

import pytest
from pytest_bdd import given, parsers, scenarios, then

from conftest import AGREED_DECISIONS, ANSWER, FINDINGS, QUESTION, REPO_ROOT, add_fake_run, changed_files, commit, fake_calls, mark_for_review, pull_request, write_fake_gh
from replay import replayed

scenarios(str(REPO_ROOT / "features" / "measure.feature"))


MEASURES = [
    "rounds",
    "must-findings",
    "failed-runs",
    "stuck",
    "questions",
    "changed-lines",
    "lead-time",
    "must-threads",
    "shift-right-threads",
]

USAGE = r"(?P<input>\d+) input, (?P<creation>\d+) cache creation, (?P<read>\d+) cache read and (?P<output>\d+) output tokens"

THREADS = {
    "had a thread read as must": ({"stance": "agree", "severity": "must"}, {}),
    "had a thread read as nit that the human resolved as must": ({"stance": "agree", "severity": "nit"}, {"severity": "must"}),
    "had a thread read as must that the human resolved as nit": ({"stance": "agree", "severity": "must"}, {"severity": "nit"}),
    "had a thread marked shift right": ({"stance": "push-back", "shift-right": True}, {}),
    "had a thread marked shift right that the human resolved as not shift right": (
        {"stance": "push-back", "shift-right": True},
        {"shift-right": False},
    ),
    "had a thread the human resolved before any reply": (None, {}),
    'had a thread read as must breaking the policy "tests"': ({"stance": "agree", "severity": "must", "policy": "tests"}, {}),
    'had a thread read as nit that the human resolved as must breaking the policy "tests"': (
        {"stance": "agree", "severity": "nit"},
        {"severity": "must", "policy": "tests"},
    ),
    'had a thread read as must breaking the policy "tests" that the human resolved as must': (
        {"stance": "agree", "severity": "must", "policy": "tests"},
        {"severity": "must"},
    ),
}

THREAD_MEASURES = ["must-threads", "shift-right-threads"]


@pytest.fixture
def merged():
    """Counts the changes merged so far, so that each takes a branch of its own."""
    return []


@pytest.fixture
def discussed():
    """Names, for each change taken to an open pull request so far, what it went through on the way."""
    return {}


def run(aoni_binary, workspace, environment, arguments, given=None):
    return subprocess.run(
        [str(aoni_binary), *arguments],
        cwd=workspace,
        env=environment,
        input=given,
        capture_output=True,
        text=True,
    )


def git(workspace, environment, *arguments):
    subprocess.run(["git", *arguments], cwd=workspace, env=environment, check=True, capture_output=True)


def failing_check(workspace, budget):
    """Writes a check "lint" that fails, and with budget a budget of no failed run, in the working tree."""
    if budget:
        settings = workspace / ".shampoo" / "settings.toml"
        settings.parent.mkdir(parents=True, exist_ok=True)
        settings.write_text("[state-machine.harness-repair]\nmax-failed-attempts = 0\n")
    configuration = workspace / ".shampoo" / "checks" / "lint.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text('command = "exit 1"\n')


def used_tokens(event):
    """Gives the tokens of each kind that event says the change used, as input, cache creation, cache read and output.

    "used <n> tokens" gives them all as output tokens. Gives None when event says nothing of tokens.
    """
    total = re.fullmatch(r"used (?P<output>\d+) tokens", event)
    if total:
        return {"input_tokens": 0, "cache_creation_input_tokens": 0, "cache_read_input_tokens": 0, "output_tokens": int(total["output"])}
    kinds = re.fullmatch("used " + USAGE, event)
    if kinds:
        return {
            "input_tokens": int(kinds["input"]),
            "cache_creation_input_tokens": int(kinds["creation"]),
            "cache_read_input_tokens": int(kinds["read"]),
            "output_tokens": int(kinds["output"]),
        }
    return None


def stop_with_tokens(aoni_binary, workspace, environment, branch, usage):
    """Stops the agent of the change of branch with a transcript of its own holding one message that used usage.

    The stop runs the guard, as aoni guard task does, and records the tokens in the ledger of the change.
    """
    transcript = workspace.parent / f"{branch}.jsonl"
    entry = {
        "type": "assistant",
        "uuid": secrets.token_hex(16),
        "message": {
            "id": f"msg_{secrets.token_hex(12)}",
            "type": "message",
            "role": "assistant",
            "model": "claude-opus-4-5",
            "content": [{"type": "text", "text": "Done."}],
            "usage": usage,
        },
    }
    transcript.write_text(json.dumps(entry) + "\n")
    stop = json.dumps(
        {"session_id": secrets.token_hex(16), "transcript_path": str(transcript), "hook_event_name": "Stop", "stop_hook_active": False}
    )
    result = run(aoni_binary, workspace, environment, ["hook", "task"], stop)
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["code"] == 0, result.stdout


def open_pull_request(aoni_binary, workspace, environment, fake_gh, branch, lines, event=""):
    """Takes the change of branch, created now from master, to an open pull request, through the commands of aoni.

    The change commits a file of lines lines. event names what else the change went through on the way: a change
    that used tokens records them at the stop that sends it to AgentReview, in place of aoni guard task.
    """
    created = environment
    if event == "was created a day before":
        created = {**environment, "GIT_COMMITTER_DATE": f"{int(time.time()) - 24 * 60 * 60} +0000"}
    git(workspace, environment, "switch", "-q", "--detach", "master")
    if branch_exists(workspace, environment, branch):
        git(workspace, environment, "branch", "-q", "-D", branch)
    git(workspace, created, "switch", "-q", "-c", branch)
    if event == "asked a question":
        assert run(aoni_binary, workspace, environment, ["ask"], json.dumps(QUESTION)).returncode == 0
        assert run(aoni_binary, workspace, environment, ["answer"], json.dumps(ANSWER)).returncode == 0
    assert run(aoni_binary, workspace, environment, ["agree"], json.dumps(AGREED_DECISIONS)).returncode == 0
    (workspace / f"{branch}.txt").write_text("".join(f"line {line}\n" for line in range(lines)))
    git(workspace, environment, "add", "--", f"{branch}.txt")
    git(workspace, environment, "commit", "-q", "-m", f"Add {branch}")
    if event in ("failed a run", "ran over the budget"):
        failing_check(workspace, event == "ran over the budget")
        assert run(aoni_binary, workspace, environment, ["guard", "task"]).returncode == 1
        shutil.rmtree(workspace / ".shampoo")
        if event == "ran over the budget":
            assert run(aoni_binary, workspace, environment, ["answer"], json.dumps(ANSWER)).returncode == 0
    mark_for_review(workspace)
    usage = used_tokens(event)
    if usage is None:
        assert run(aoni_binary, workspace, environment, ["guard", "task"]).returncode == 0
    else:
        stop_with_tokens(aoni_binary, workspace, environment, branch, usage)
    if event == "had a must finding":
        must = json.dumps({"findings": [{**FINDINGS["must"], "at": [{"file": f"{branch}.txt", "line": 1}]}]})
        assert run(aoni_binary, workspace, environment, ["review"], must).returncode == 0
        assert run(aoni_binary, workspace, environment, ["guard", "task"]).returncode == 0
    assert run(aoni_binary, workspace, environment, ["review"], json.dumps({"findings": []})).returncode == 0
    if event in THREADS:
        discuss(aoni_binary, workspace, environment, branch, *THREADS[event])
    assert run(aoni_binary, workspace, environment, ["approve"]).returncode == 0
    commits = [commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment))])


def discuss(aoni_binary, workspace, environment, branch, reply, resolution):
    """Discusses the change of branch in HumanReview in one thread, which the agent's reply classifies or marks.

    With no reply the human resolves the thread before the agent replies. The human resolves the thread with
    resolution beside the answer. A thread the reply agrees in sends the change back to Editing, from which it
    comes back to HumanReview through another review with no findings.
    """
    comment = {"answer": "Greet with the given name", "at": {"file": f"{branch}.txt", "side": "new", "start": 1, "end": 1}}
    assert run(aoni_binary, workspace, environment, ["answer"], json.dumps(comment)).returncode == 0
    if reply is not None:
        replied = {"grounds": "The decisions recorded in Scoping do not settle which name to greet with", **reply}
        assert run(aoni_binary, workspace, environment, ["review", "--reply", "1"], json.dumps(replied)).returncode == 0
    resolved = {"answer": "Resolved", "thread": 1, "choice": "resolve", **resolution}
    assert run(aoni_binary, workspace, environment, ["answer"], json.dumps(resolved)).returncode == 0
    if reply is not None and reply["stance"] == "agree":
        assert run(aoni_binary, workspace, environment, ["guard", "task"]).returncode == 0
        assert run(aoni_binary, workspace, environment, ["review"], json.dumps({"findings": []})).returncode == 0


def statistics(workspace, environment):
    """Gives the files of the statistics records that aoni keeps in the git common directory."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    return sorted((Path(common) / "aoni" / "statistics").glob("*.json"))


def branch_exists(workspace, environment, branch):
    found = subprocess.run(
        ["git", "rev-parse", "--verify", "--quiet", f"refs/heads/{branch}"], cwd=workspace, env=environment, capture_output=True
    )
    return found.returncode == 0


def write_cost_check(workspace, name, command):
    """Writes in the working tree a check name that runs command, and settings that name it the cost check."""
    check = workspace / ".shampoo" / "checks" / f"{name}.toml"
    check.parent.mkdir(parents=True, exist_ok=True)
    check.write_text(f'command = {json.dumps(command)}\nsize = "small"\n')
    (workspace / ".shampoo" / "settings.toml").write_text(f"[state-machine.workflow-review]\ncost-check = {json.dumps(name)}\n")


@contextlib.contextmanager
def other_pull_requests_kept(fake_gh, branch):
    """Keeps the pull requests of branches other than branch in fake_gh as they were before the block."""
    github = fake_gh / "github.json"
    earlier = json.loads(github.read_text())["pull_requests"] if github.exists() else []
    yield
    state = json.loads(github.read_text())
    state["pull_requests"] = [p for p in earlier if p["headRefName"] != branch] + state["pull_requests"]
    github.write_text(json.dumps(state))


def merge(aoni_binary, workspace, environment, fake_gh, merged, lines, event=""):
    """Merges a change of lines changed lines on a branch of its own through aoni next, then returns to the branch.

    event names what else the change went through on the way, as for open_pull_request.

    The pull requests of other branches, such as the change of the branch merged before, stay as they were.

    Gives what aoni next said.
    """
    current = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    branch = f"merged-{len(merged) + 1}"
    with other_pull_requests_kept(fake_gh, branch):
        open_pull_request(aoni_binary, workspace, environment, fake_gh, branch, lines, event)
        if event == "was costly":
            write_cost_check(workspace, "costly", "exit 1")
        result = run(aoni_binary, workspace, environment, ["next"])
        if event == "was costly":
            (workspace / ".shampoo" / "checks" / "costly.toml").unlink()
            (workspace / ".shampoo" / "settings.toml").unlink()
        assert result.returncode == 0, result.stderr
        assert json.loads(result.stdout)["state"] == "Merged", result.stdout
    merged.append(branch)
    git(workspace, environment, "switch", "-q", current)
    return json.loads(result.stdout)


@given(parsers.parse("{count:d} merged changes of 1 to {most:d} changed lines"))
@replayed("merged", "discussed")
def merged_changes_spread(aoni_binary, workspace, environment, fake_gh, merged, count, most):
    """Merges count changes, the k-th of them of k changed lines, so that most is count."""
    assert count == most
    for lines in range(1, count + 1):
        merge(aoni_binary, workspace, environment, fake_gh, merged, lines)


@given(parsers.parse("{count:d} merged changes of 1 to {most:d} changed lines recorded before the threads were measured"))
@replayed("merged", "discussed")
def merged_changes_before_threads(aoni_binary, workspace, environment, fake_gh, merged, count, most):
    """Merges count changes as for merged_changes_spread, then removes the measures of threads from their records."""
    assert count == most
    for lines in range(1, count + 1):
        merge(aoni_binary, workspace, environment, fake_gh, merged, lines)
    records = [path for path in statistics(workspace, environment) if "review" not in json.loads(path.read_text())]
    assert len(records) == count, records
    for path in records:
        record = json.loads(path.read_text())
        path.write_text(json.dumps({key: value for key, value in record.items() if key not in THREAD_MEASURES}))


@given(parsers.parse("{count:d} merged changes of 1 to {most:d} changed lines recorded before the approval was recorded"))
@replayed("merged", "discussed")
def merged_changes_before_approval(aoni_binary, workspace, environment, fake_gh, merged, count, most):
    """Merges count changes as for merged_changes_spread, then removes the approval from their records."""
    assert count == most
    for lines in range(1, count + 1):
        merge(aoni_binary, workspace, environment, fake_gh, merged, lines)
    records = [path for path in statistics(workspace, environment) if "review" not in json.loads(path.read_text())]
    assert len(records) == count, records
    for path in records:
        record = json.loads(path.read_text())
        path.write_text(json.dumps({key: value for key, value in record.items() if key != "approval"}))


@given(parsers.parse("a merged change of {lines:d} changed line recorded before must threads were listed, which {event}"))
@replayed("merged", "discussed")
def merged_change_before_listing(aoni_binary, workspace, environment, fake_gh, merged, lines, event):
    """Merges a change of lines changed lines after it went through event, then keeps in its record only the change and its measures."""
    merge(aoni_binary, workspace, environment, fake_gh, merged, lines, event)
    records = [path for path in statistics(workspace, environment) if json.loads(path.read_text()).get("change") == merged[-1] and "review" not in json.loads(path.read_text())]
    assert len(records) == 1, records
    record = json.loads(records[0].read_text())
    records[0].write_text(json.dumps({key: value for key, value in record.items() if key in ["change", "creation", *MEASURES]}))


@given(parsers.parse("{count:d} merged changes of 1 to {most:d} changed lines that each {event}"))
@replayed("merged", "discussed")
def merged_changes_spread_after(aoni_binary, workspace, environment, fake_gh, merged, discussed, count, most, event):
    """Merges count changes as for merged_changes_spread, each after it went through event."""
    assert count == most
    for lines in range(1, count + 1):
        merge(aoni_binary, workspace, environment, fake_gh, merged, lines, event)
        discussed[merged[-1]] = event


@given(
    parsers.re(r"(?P<count>\d+) merged changes of (?P<lines>\d+) changed lines? each"),
    converters={"count": int, "lines": int},
)
@replayed("merged", "discussed")
def merged_changes_alike(aoni_binary, workspace, environment, fake_gh, merged, count, lines):
    for _ in range(count):
        merge(aoni_binary, workspace, environment, fake_gh, merged, lines)


@given(
    parsers.re(r"a merged change of (?P<lines>\d+) changed lines? that (?:(?P<event>.+) and )?reviewed the workflow"),
    converters={"lines": int},
)
@replayed("merged", "discussed")
def merged_change_reviewed_workflow(aoni_binary, workspace, environment, fake_gh, merged, lines, event):
    said = merge(aoni_binary, workspace, environment, fake_gh, merged, lines, event or "")
    assert said["action"] == "review-workflow", said


def recorded_review(workspace, environment):
    """Gives the file of the workflow review that aoni recorded last."""
    reviews = [path for path in statistics(workspace, environment) if "review" in json.loads(path.read_text())]
    assert reviews, statistics(workspace, environment)
    return max(reviews, key=lambda path: int(path.stem))


@given(parsers.re(r"a merged change of (?P<lines>\d+) changed lines? whose workflow review was not recorded"), converters={"lines": int})
@replayed("merged", "discussed")
def merged_change_review_lost(aoni_binary, workspace, environment, fake_gh, merged, lines):
    """Merges a change that reviews the workflow, then removes its workflow review, as an aoni next that failed to record it."""
    said = merge(aoni_binary, workspace, environment, fake_gh, merged, lines)
    assert said["action"] == "review-workflow", said
    recorded_review(workspace, environment).unlink()


@given(
    parsers.re(r"a merged change of (?P<lines>\d+) changed lines? whose workflow review was recorded with no change named"),
    converters={"lines": int},
)
@replayed("merged", "discussed")
def merged_change_review_unnamed(aoni_binary, workspace, environment, fake_gh, merged, lines):
    """Merges a change that reviews the workflow, then removes the change from the record of its workflow review."""
    said = merge(aoni_binary, workspace, environment, fake_gh, merged, lines)
    assert said["action"] == "review-workflow", said
    review = recorded_review(workspace, environment)
    review.write_text(json.dumps({key: value for key, value in json.loads(review.read_text()).items() if key != "change"}))


@given(parsers.parse('the change "{branch}" has reviewed the workflow'))
@replayed("merged", "discussed")
def change_reviewed_workflow(aoni_binary, workspace, environment, branch):
    """Runs aoni next on the merged change of branch, which says to review the workflow, then returns to the branch."""
    current = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    git(workspace, environment, "switch", "-q", branch)
    result = run(aoni_binary, workspace, environment, ["next"])
    git(workspace, environment, "switch", "-q", current)
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["action"] == "review-workflow", result.stdout


@given(parsers.parse('the workflow review of the change "{branch}" was recorded with no change named'))
def review_unnamed(workspace, environment, branch):
    """Removes the change from the record of the workflow review of the change of branch, as an aoni that named none."""
    review = recorded_review(workspace, environment)
    assert json.loads(review.read_text()) == {"review": "workflow", "change": branch}, review.read_text()
    review.write_text(json.dumps({"review": "workflow"}))


@then(parsers.parse('a workflow review of the change "{branch}" is recorded'))
def review_recorded(workspace, environment, branch):
    assert json.loads(recorded_review(workspace, environment).read_text()) == {"review": "workflow", "change": branch}


@given(
    parsers.re(r"a merged change of (?P<lines>\d+) changed lines? that (?P<event>.+)(?<!reviewed the workflow)"),
    converters={"lines": int},
)
@replayed("merged", "discussed")
def merged_change_after(aoni_binary, workspace, environment, fake_gh, merged, discussed, lines, event):
    merge(aoni_binary, workspace, environment, fake_gh, merged, lines, event)
    discussed[merged[-1]] = event


@given(parsers.re(r"a merged change of (?P<lines>\d+) changed lines?"), converters={"lines": int})
@replayed("merged", "discussed")
def merged_change(aoni_binary, workspace, environment, fake_gh, merged, lines):
    merge(aoni_binary, workspace, environment, fake_gh, merged, lines)


@given(parsers.re(r"an abandoned change of (?P<lines>\d+) changed lines?"), converters={"lines": int})
@replayed("merged", "discussed")
def abandoned_change(aoni_binary, workspace, environment, lines):
    """Abandons in Stuck a change of lines changed lines on the branch "abandoned", then returns to the branch."""
    current = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    git(workspace, environment, "switch", "-q", "--detach", "master")
    git(workspace, environment, "switch", "-q", "-c", "abandoned")
    assert run(aoni_binary, workspace, environment, ["agree"], json.dumps(AGREED_DECISIONS)).returncode == 0
    (workspace / "abandoned.txt").write_text("".join(f"line {line}\n" for line in range(lines)))
    git(workspace, environment, "add", "--", "abandoned.txt")
    git(workspace, environment, "commit", "-q", "-m", "Add abandoned")
    failing_check(workspace, True)
    assert run(aoni_binary, workspace, environment, ["guard", "task"]).returncode == 1
    shutil.rmtree(workspace / ".shampoo")
    abandon = json.dumps({**ANSWER, "choice": "abandon"})
    assert run(aoni_binary, workspace, environment, ["answer"], abandon).returncode == 0
    result = run(aoni_binary, workspace, environment, ["next"])
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["state"] == "Abandoned", result.stdout
    git(workspace, environment, "switch", "-q", current)


@given(
    parsers.re(
        r"the change has come to an open pull request with (?P<lines>\d+) changed lines?(?: after it (?P<event>.+))?"
    )
)
def change_at_open_pull_request(aoni_binary, workspace, environment, fake_gh, discussed, lines, event):
    """Takes the change of the branch to an open pull request, as for open_pull_request.

    The pull requests of other branches, such as a change merged before, stay as they were.
    """
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    with other_pull_requests_kept(fake_gh, branch):
        open_pull_request(aoni_binary, workspace, environment, fake_gh, branch, int(lines), event or "")
    discussed[branch] = event or ""


@given('"aoni next" has said to review the workflow')
def said_to_review_workflow(aoni_binary, workspace, environment):
    result = run(aoni_binary, workspace, environment, ["next"])
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["action"] == "review-workflow", result.stdout


@given(parsers.parse('"aoni next" has given the "action" "{action}"'))
def next_gave_action(aoni_binary, workspace, environment, action):
    result = run(aoni_binary, workspace, environment, ["next"])
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["action"] == action, result.stdout


@then(parsers.parse('"aoni next" still gives the "action" "{action}"'))
def next_still_gives_action(aoni_binary, workspace, environment, action):
    result = run(aoni_binary, workspace, environment, ["next"])
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["action"] == action, result.stdout


def outlier_matches(outlier, measure, branch, value, limit):
    return (
        outlier["change"] == branch
        and outlier["measure"] == measure
        and math.isclose(outlier["value"], float(value), abs_tol=0.005)
        and math.isclose(outlier["limit"], float(limit), abs_tol=0.005)
    )


@then(parsers.parse('the "outliers" on stdout are "{measure}" of the change "{branch}" at {value} beyond {limit}'))
def outliers_are(result, measure, branch, value, limit):
    outliers = json.loads(result.stdout)["outliers"]
    assert len(outliers) == 1, outliers
    assert outlier_matches(outliers[0], measure, branch, value, limit), outliers


@then(parsers.parse('the "outliers" on stdout hold "{measure}" of the change "{branch}" at {value} beyond {limit}'))
def outliers_hold(result, measure, branch, value, limit):
    outliers = json.loads(result.stdout)["outliers"]
    assert any(outlier_matches(outlier, measure, branch, value, limit) for outlier in outliers), outliers


@then(parsers.re(r'the "reviews" on stdout hold (?P<count>\d+) failed workflow reviews?'), converters={"count": int})
def reviews_hold(result, count):
    reviews = json.loads(result.stdout)["reviews"]
    assert len(reviews) == count, reviews


@then(parsers.parse('the review {index:d} on stdout was raised for "{measure}" of the change "{branch}" at {value} beyond {limit}'))
def review_raised_for(result, index, measure, branch, value, limit):
    outliers = json.loads(result.stdout)["reviews"][index - 1]["outliers"]
    assert len(outliers) == 1, outliers
    assert outlier_matches(outliers[0], measure, branch, value, limit), outliers


@then(parsers.parse('the review {index:d} on stdout was judged by "{measure}" from {before} to {after}, {verdict}'))
def review_judged_by(result, index, measure, before, after, verdict):
    effect = json.loads(result.stdout)["reviews"][index - 1]["effect"]
    entry = next(entry for entry in effect if entry["measure"] == measure)
    assert math.isclose(entry["before"], float(before), abs_tol=0.005), entry
    assert math.isclose(entry["after"], float(after), abs_tol=0.005), entry
    assert entry["verdict"] == verdict, entry


@then('aoni has run no "gh issue"')
def gh_issue_not_run(fake_gh):
    calls = fake_calls(fake_gh)
    assert not [call for call in calls if call[:1] == ["issue"]], calls


@then(parsers.parse('the measures recorded for the change "{branch}" hold "{measure}" at {value:d}'))
def recorded_measure(workspace, environment, branch, measure, value):
    records = [json.loads(path.read_text()) for path in statistics(workspace, environment)]
    recorded = [record for record in records if record.get("change") == branch and "creation" in record]
    assert len(recorded) == 1, records
    assert recorded[0].get(measure) == value, recorded[0]


@then(parsers.parse('the measures recorded for the change "{branch}" hold the "approval" {approval}'))
def recorded_approval(workspace, environment, branch, approval):
    records = [json.loads(path.read_text()) for path in statistics(workspace, environment)]
    recorded = [record for record in records if record.get("change") == branch and "creation" in record]
    assert len(recorded) == 1, records
    assert recorded[0].get("approval") == json.loads(approval), recorded[0]


@then(parsers.parse('the "effect" on stdout holds "{measure}" from {before} to {after}, {verdict}'))
def effect_holds(result, measure, before, after, verdict):
    effect = json.loads(result.stdout)["effect"]
    measures = [entry["measure"] for entry in effect]
    assert measures == [known for known in MEASURES if known in measures], effect
    assert MEASURES[: MEASURES.index("lead-time") + 1] == measures[: MEASURES.index("lead-time") + 1], effect
    entry = next(entry for entry in effect if entry["measure"] == measure)
    assert math.isclose(entry["before"], float(before), abs_tol=0.005), entry
    assert math.isclose(entry["after"], float(after), abs_tol=0.005), entry
    assert entry["verdict"] == verdict, entry


@then(parsers.parse('the "effect" on stdout holds no "{measure}"'))
def effect_lacks(result, measure):
    effect = json.loads(result.stdout)["effect"]
    assert measure not in [entry["measure"] for entry in effect], effect


def must_thread_of(branch, event):
    """The must thread of the change of branch, with the entries discuss recorded in it for event."""
    reply, resolution = THREADS[event]
    replies = [] if reply is None else [{"grounds": "The decisions recorded in Scoping do not settle which name to greet with", **reply}]
    return {
        "change": branch,
        "at": {"file": f"{branch}.txt", "side": "new", "start": 1, "end": 1},
        "entries": [{"answer": "Greet with the given name"}, *replies, {"answer": "Resolved", "choice": "resolve", **resolution}],
    }


def lists_must_thread(listed, branch, event, policy):
    """Whether listed is the must thread of the change of branch after event, breaking policy, or no named policy when None."""
    expected = must_thread_of(branch, event)
    return (
        {key: listed.get(key) for key in ("change", "at", "entries")} == expected
        and listed.get("policy") == policy
        and (policy is not None or "policy" not in listed)
    )


@then(parsers.parse('the "must-threads" on stdout are a thread of the change "{branch}" breaking {breaking}'))
def must_threads_are(result, discussed, branch, breaking):
    policy = None if breaking == "no named policy" else breaking.removeprefix('the policy "').removesuffix('"')
    threads = json.loads(result.stdout)["must-threads"]
    assert len(threads) == 1, threads
    assert lists_must_thread(threads[0], branch, discussed[branch], policy), threads


@then(
    parsers.parse(
        'the "must-threads" on stdout are one thread breaking the policy "{policy}" for each merged change, in the order they were merged'
    )
)
def must_threads_of_merged(result, merged, discussed, policy):
    threads = json.loads(result.stdout)["must-threads"]
    assert len(threads) == len(merged), threads
    assert all(lists_must_thread(listed, branch, discussed[branch], policy) for listed, branch in zip(threads, merged)), threads


@then('the "must-threads" on stdout are none')
def no_must_threads(result):
    assert "must-threads" not in json.loads(result.stdout), result.stdout


@given(parsers.parse('a check "{name}" that prints its records and exits 1'))
def check_printing_records(workspace, name):
    check = workspace / ".shampoo" / "checks" / f"{name}.toml"
    check.parent.mkdir(parents=True, exist_ok=True)
    check.write_text('command = "cat <records>; exit 1"\n')


@given(parsers.parse('"aoni next" has exited {code:d}'))
def next_exited(aoni_binary, workspace, environment, code):
    result = run(aoni_binary, workspace, environment, ["next"])
    assert result.returncode == code, (result.stdout, result.stderr)


def costly(result, check, branch):
    """Gives the output of the cost check on stdout, which must be check on the change of branch."""
    verdict = json.loads(result.stdout)["costly"]
    assert verdict["change"] == branch and verdict["check"] == check, verdict
    return verdict["output"]


@then(parsers.parse('the "costly" on stdout is the check "{check}" of the change "{branch}" with "{output}"'))
def costly_is(result, check, branch, output):
    assert output in costly(result, check, branch)


@then(
    parsers.parse(
        'the "costly" on stdout is the check "{check}" of the change "{branch}" with the records of every merged change, the change "{last}" last'
    )
)
def costly_with_records(workspace, environment, result, check, branch, last):
    given = [json.loads(line) for line in costly(result, check, branch).splitlines() if line.strip()]
    paths = sorted(statistics(workspace, environment), key=lambda path: int(path.stem))
    recorded = [record for record in (json.loads(path.read_text()) for path in paths) if "creation" in record]
    assert recorded[-1]["change"] == last, recorded
    assert given == recorded, given


@then(
    parsers.parse(
        'the "costly" on stdout is the check "{check}" of the change "{branch}" with the records of the merged changes up to the change "{last}", none of the change "{later}"'
    )
)
def costly_with_records_up_to(workspace, environment, result, check, branch, last, later):
    given = [json.loads(line) for line in costly(result, check, branch).splitlines() if line.strip()]
    paths = sorted(statistics(workspace, environment), key=lambda path: int(path.stem))
    recorded = [record for record in (json.loads(path.read_text()) for path in paths) if "creation" in record]
    changes = [record["change"] for record in recorded]
    assert changes.index(later) > changes.index(last), changes
    assert given == recorded[: changes.index(last) + 1], given


@then(parsers.re(r'the last record the check "(?P<check>[^"]+)" printed holds "changed-lines" at (?P<lines>\d+) and ' + USAGE))
def last_record_printed(result, check, lines, input, creation, read, output):
    verdict = json.loads(result.stdout)["costly"]
    assert verdict["check"] == check, verdict
    last = [json.loads(line) for line in verdict["output"].splitlines() if line.strip()][-1]
    assert last["changed-lines"] == int(lines), last
    assert last["tokens"] == {"input": int(input), "cache-creation": int(creation), "cache-read": int(read), "output": int(output)}, last


def minutes_ago(minutes):
    """Gives the time minutes minutes ago as GitHub gives a timestamp, in UTC to the second."""
    return datetime.fromtimestamp(time.time() - float(minutes) * 60, timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def update_pull_request(fake_gh, change):
    """Applies change to the one pull request the fake gh knows, as GitHub would give it from then on."""
    github = json.loads((fake_gh / "github.json").read_text())
    (pr,) = github["pull_requests"]
    change(pr)
    (fake_gh / "github.json").write_text(json.dumps(github))


@given("a commit has been pushed to the pull request after the branch head")
def commit_pushed_after_head(fake_gh, workspace, environment):
    """Makes gh give a commit after the branch head as the last of the pull request, as when CI pushes one."""
    after = subprocess.run(
        ["git", "commit-tree", "HEAD^{tree}", "-p", "HEAD", "-m", "Pushed by CI"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    pushed = commit(workspace, environment, after)
    update_pull_request(fake_gh, lambda pr: pr["commits"].append(pushed))


def commit_named(fake_gh, workspace, environment, name):
    """Gives the sha of the commit a scenario names, that of the last commit from what gh gives of the pull request."""
    if name == "the last commit of the pull request":
        (pr,) = json.loads((fake_gh / "github.json").read_text())["pull_requests"]
        return pr["commits"][-1]["oid"]
    return commit(workspace, environment, {"the branch head": "HEAD", "the commit before the branch head": "HEAD~"}[name])["oid"]


@given(
    parsers.re(
        r"a run on (?P<revision>the branch head|the commit before the branch head|the last commit of the pull request) created (?P<created>[\d.]+) minutes? ago "
        r"and updated (?P<updated>[\d.]+) minutes? ago"
    )
)
def run_created_and_updated(fake_gh, workspace, environment, revision, created, updated):
    """Makes gh list a run of the workflow "build" that succeeded on the commit, created and last updated then."""
    branch = subprocess.run(
        ["git", "branch", "--show-current"], cwd=workspace, env=environment, check=True, capture_output=True, text=True
    ).stdout.strip()
    number = len(json.loads((fake_gh / "github.json").read_text())["runs"]) + 1
    sha = commit_named(fake_gh, workspace, environment, revision)
    add_fake_run(
        fake_gh,
        {
            "databaseId": number,
            "workflowName": "build",
            "headBranch": branch,
            "headSha": sha,
            "status": "completed",
            "conclusion": "success",
            "url": f"https://github.com/octo/greeting/actions/runs/{number}",
            "createdAt": minutes_ago(created),
            "updatedAt": minutes_ago(updated),
        },
    )


@given(parsers.parse("the pull request was opened {minutes:d} minutes ago"))
def pull_request_opened_ago(fake_gh, minutes):
    """Makes gh give the "createdAt" of the pull request minutes ago."""

    def opened(pr):
        pr["createdAt"] = minutes_ago(minutes)

    update_pull_request(fake_gh, opened)


@given(
    parsers.re(
        r'"(?P<reviewer>[^"]+)" has (?P<review>approved|commented on) '
        r"(?P<revision>the branch head on the pull request|the last commit of the pull request) (?P<minutes>[\d.]+) minutes ago"
    )
)
def reviewed_ago(fake_gh, workspace, environment, reviewer, review, revision, minutes):
    """Makes gh give the review of the user on the commit after the others, submitted minutes ago, as the REST API gives it."""
    oid = commit_named(fake_gh, workspace, environment, revision.removesuffix(" on the pull request"))

    def reviewed(pr):
        pr["reviews"].append(
            {
                "id": len(pr["reviews"]) + 1,
                "user": {"login": reviewer, "type": "User"},
                "body": "",
                "state": {"approved": "APPROVED", "commented on": "COMMENTED"}[review],
                "submitted_at": minutes_ago(minutes),
                "commit_id": oid,
                "author_association": "MEMBER",
            }
        )

    update_pull_request(fake_gh, reviewed)


@given("the pull request has been merged on GitHub")
def pull_request_merged_on_github(fake_gh):
    """Makes gh give the pull request merged, as when a human merged it before aoni next."""

    def merged(pr):
        pr["state"] = "MERGED"
        pr["mergeable"] = "UNKNOWN"

    update_pull_request(fake_gh, merged)


@then(parsers.parse('the measures recorded for the change "{branch}" hold no "{key}"'))
def recorded_without(workspace, environment, branch, key):
    records = [json.loads(path.read_text()) for path in statistics(workspace, environment)]
    recorded = [record for record in records if record.get("change") == branch and "creation" in record]
    assert len(recorded) == 1, records
    assert key not in recorded[0], recorded[0]


@then(parsers.parse('the last record the check "{check}" printed holds "{key}" at {value:d}'))
def last_record_printed_holds(result, check, key, value):
    verdict = json.loads(result.stdout)["costly"]
    assert verdict["check"] == check, verdict
    last = [json.loads(line) for line in verdict["output"].splitlines() if line.strip()][-1]
    assert last.get(key) == value, last
