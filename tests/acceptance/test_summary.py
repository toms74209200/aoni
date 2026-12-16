import json
import re
import subprocess
from pathlib import Path

from pytest_bdd import given, parsers, scenarios, then

from conftest import (
    AGREED_DECISIONS,
    ANSWER,
    FINDINGS,
    QUESTION,
    REPO_ROOT,
    changed_files,
    commit,
    pull_request,
    tree_of,
    write_fake_gh,
)

scenarios(str(REPO_ROOT / "features" / "summary.feature"))

COMMENT = {
    "answer": "Greet with the name the user gave, not the login name",
    "at": {"file": "greeting.txt", "side": "new", "start": 1, "end": 1},
}

IMO_REPLY = {
    "stance": "push-back",
    "grounds": "The scope agreed in Scoping greets with the name given as the first argument, which this line does",
    "severity": "imo",
}

RESOLUTION = {"answer": "Resolved", "choice": "resolve"}


def backticked_decisions(run):
    """The agreed decisions whose scope holds a run of run backticks, none when run is 0."""
    return {**AGREED_DECISIONS, "scope": f"Greet the user by {'`' * run}name{'`' * run}"}


def run_aoni(aoni_binary, workspace, environment, arguments, stdin):
    return subprocess.run(
        [str(aoni_binary), *arguments],
        cwd=workspace,
        env=environment,
        input=stdin,
        capture_output=True,
        text=True,
    )


def note(heading, fields):
    """The body of a note: its heading, then a line "<key>: <value>" for each field and each item of a list."""
    lines = [heading]
    for key, value in fields:
        lines += [f"{key}: {item}" for item in (value if isinstance(value, list) else [value])]
    return "\n".join(lines)


def scoping_note(decisions, *extra):
    return note("Scoping", [*((key, decisions[key]) for key in ("scope", "done_when", "approach", "commit_plan")), *extra])


def finding_note(severity, resolution):
    fields = [(key, value) for key, value in FINDINGS[severity].items() if key != "severity"]
    return note(f"AgentReview {severity}, {resolution}", fields)


def approval_note(tree, *by, rules=()):
    """The note of the approval: its tree, its "by" when given, and a line "rules" for each rule it names."""
    return note("Approval", [("tree", tree), *(("by", name) for name in by), *(("rules", rule) for rule in rules)])


def rule_names(workspace):
    """The names of the rules committed in the scenario, the stems of their files, in the order of their names."""
    return sorted(path.stem for path in (workspace / ".shampoo" / "rules").glob("*.toml"))


NOTES = {
    "the decisions of Scoping": lambda tree, rules: scoping_note(AGREED_DECISIONS),
    "the decisions of Scoping with the skip": lambda tree, rules: scoping_note(AGREED_DECISIONS, ("skip_human_review", "true")),
    "the answered question": lambda tree, rules: note(
        "Asking",
        [*((key, QUESTION[key]) for key in ("decision", "alternatives", "tradeoffs")), ("answer", ANSWER["answer"])],
    ),
    "the imo finding declined": lambda tree, rules: finding_note("imo", "declined"),
    "the nit finding accepted": lambda tree, rules: finding_note("nit", "accepted"),
    "thread 1 read as imo": lambda tree, rules: note(
        "HumanReview",
        [
            *COMMENT["at"].items(),
            ("answer", COMMENT["answer"]),
            *IMO_REPLY.items(),
            *RESOLUTION.items(),
        ],
    ),
    "the approval by the human": lambda tree, rules: approval_note(tree, "human"),
    "the approval by the rule": lambda tree, rules: approval_note(tree, "rule", rules=rules),
    "the approval by the rules with no rule named": lambda tree, rules: approval_note(tree, "rule"),
    "the approval with no approver": lambda tree, rules: approval_note(tree),
}

NAMED_RULES = re.compile(r'the approval by the rules? (?P<names>"[^"]+"(?: and "[^"]+")*)')


def code_block(fence, notes):
    return f"{fence}\n" + "\n\n".join(notes) + f"\n{fence}"


def named_note(name, tree, rules):
    """The note named: the approval by the rules named in quotes, or one of NOTES, given the rules of the scenario."""
    named = NAMED_RULES.fullmatch(name)
    if named:
        return approval_note(tree, "rule", rules=re.findall(r'"([^"]+)"', named["names"]))
    return NOTES[name](tree, rules)


def named_notes(parts, tree, rules):
    """The notes named as "X", "X and of Y" or "X, of Y and of Z", in order."""
    names = re.split(r", of | and of ", parts)
    return [named_note(name, tree, rules) for name in names]


@given(parsers.parse('the branch "{branch}" has no pull request'))
def no_pull_request(fake_gh, branch):
    write_fake_gh(fake_gh, [])


@given(parsers.parse('the pull request of the branch "{branch}" is open'))
def pull_request_open(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment, "HEAD~"), commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment))])


@given(parsers.parse('the pull request of the branch "{branch}" is open with the commit before the branch head as its last'))
def pull_request_open_before_head(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment, "HEAD~")]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment, "HEAD~"))])


@given("the question has been answered")
def question_answered(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(ANSWER))
    assert result.returncode == 0, result.stderr


@given('the ledger holds the approval by the rules without "rules"')
def approval_by_rules_without_rules(workspace, environment):
    """Rewrites the one approval of the ledger as aoni recorded an approval by the rules before it named them (#414)."""
    common = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    (approval,) = (Path(common) / "aoni" / "changes").rglob("approvals/*.json")
    record = json.loads(approval.read_text())
    assert record["by"] == "rule", record
    del record["rules"]
    approval.write_text(json.dumps(record) + "\n")


@given(parsers.parse("the scope of the change has been agreed with skip_human_review {value}"))
def scope_agreed_with_skip_human_review(aoni_binary, workspace, environment, value):
    decisions = {**AGREED_DECISIONS, "skip_human_review": json.loads(value)}
    result = run_aoni(aoni_binary, workspace, environment, ["agree"], json.dumps(decisions))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the scope of the change has been agreed with a run of {run:d} backticks in its scope"))
def scope_agreed_with_backticks(aoni_binary, workspace, environment, run):
    result = run_aoni(aoni_binary, workspace, environment, ["agree"], json.dumps(backticked_decisions(run)))
    assert result.returncode == 0, result.stderr


@given("the human's comment on a line has been recorded")
def comment_recorded(aoni_binary, workspace, environment):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps(COMMENT))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the agent's reply to thread {thread:d} that reads it as imo has been recorded"))
def reply_reading_imo_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["review", "--reply", str(thread)], json.dumps(IMO_REPLY))
    assert result.returncode == 0, result.stderr


@given(parsers.parse("the human's resolution of thread {thread:d} has been recorded"))
def resolution_recorded(aoni_binary, workspace, environment, thread):
    result = run_aoni(aoni_binary, workspace, environment, ["answer"], json.dumps({**RESOLUTION, "thread": thread}))
    assert result.returncode == 0, result.stderr


@then(parsers.re(r'the "summary" on stdout is a code block of the notes of (?P<parts>.+)'))
def summary_is(workspace, environment, result, parts):
    notes = named_notes(parts, tree_of(workspace, environment, "HEAD"), rule_names(workspace))
    assert json.loads(result.stdout)["summary"] == code_block("```", notes), result.stdout


@then(
    parsers.parse(
        'the "summary" on stdout is a code block fenced by {fence:d} backticks of the notes of the decisions of Scoping'
        " with a run of {run:d} backticks and of the approval by the human"
    )
)
def summary_fenced_by_is(workspace, environment, result, fence, run):
    notes = [
        scoping_note(backticked_decisions(run)),
        approval_note(tree_of(workspace, environment, "HEAD"), "human"),
    ]
    assert json.loads(result.stdout)["summary"] == code_block("`" * fence, notes), result.stdout


@then('"aoni next" gives the same "summary" again')
def next_gives_same_summary(aoni_binary, workspace, environment, result):
    again = run_aoni(aoni_binary, workspace, environment, ["next"], None)
    assert again.returncode == 0, again.stderr
    first = json.loads(result.stdout)["summary"]
    assert first, result.stdout
    assert json.loads(again.stdout)["summary"] == first, again.stdout
