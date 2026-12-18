import json
import re
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import (
    AGREED_DECISIONS,
    FINDINGS,
    REPO_ROOT,
    RULE_JUDGE,
    SEVERITY,
    WHITE_SPACE,
    commit_titled,
    fix_must_finding,
    listed_findings,
    mark_for_review,
    run_review,
)

scenarios(str(REPO_ROOT / "features" / "review.feature"))

FIELDS_OF_OTHER_SEVERITIES = {
    "title": "Greet the user when no name is given",
    "fix": "Spell greeting in the help",
    "evidence": "greet wraps fmt.Println and is called once",
}


PLACES = {
    "a line": lambda commit: {"file": "greeting", "line": 1},
    "a removed line": lambda commit: {"file": "greeting", "line": 1, "side": "old"},
    "a commit": lambda commit: {"commit": commit},
    "a line of a commit message": lambda commit: {"commit": commit, "body-line": 1},
    "an empty object": lambda commit: {},
    "a file without a line": lambda commit: {"file": "greeting.go"},
    "a line without a file": lambda commit: {"line": 1},
    "a line that is not a number": lambda commit: {"file": "greeting.go", "line": "1"},
    "a line on an unknown side": lambda commit: {"file": "greeting.go", "line": 1, "side": "left"},
    "a line with a commit": lambda commit: {"file": "greeting.go", "line": 1, "commit": commit},
    "a commit with a side": lambda commit: {"commit": commit, "side": "old"},
    "a line of a commit message that is not a number": lambda commit: {"commit": commit, "body-line": "1"},
    "a string": lambda commit: "greeting.go:1",
}

CAUSES = {
    **{place: lambda commit, located=located: [located(commit)] for place, located in PLACES.items()},
    "no place": lambda commit: [],
    "a line outside a list": lambda commit: {"file": "greeting.go", "line": 1},
}


def head(workspace, environment):
    return subprocess.run(
        ["git", "rev-parse", "HEAD"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()


@when('the agent runs "aoni review" with no findings', target_fixture="result")
def review_with_no_findings(aoni_binary, workspace, environment):
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": []}))


@when(parsers.re(rf'the agent runs "aoni review" with an? {SEVERITY} finding'), target_fixture="result")
def review_with_finding(aoni_binary, workspace, environment, severity):
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [FINDINGS[severity]]}))


@when('the agent runs "aoni review" with a must finding and a nit finding', target_fixture="result")
def review_with_must_and_nit_findings(aoni_binary, workspace, environment):
    review = {"findings": [FINDINGS["must"], FINDINGS["nit"]]}
    return run_review(aoni_binary, workspace, environment, json.dumps(review))


@when(parsers.parse('the agent runs "aoni {arguments}" with the input {given}'), target_fixture="result")
def run_aoni_with_input(aoni_binary, workspace, environment, arguments, given):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=given,
        capture_output=True,
        text=True,
    )


POLICY_SHAPES = {
    "": "",
    " for review": "review = true\n",
    " not for review": "review = false\n",
    " that is not TOML": "review = true\ntext = 'unclosed\n",
    " whose review is a string": 'review = "true"\n',
}


@given(parsers.re(r'a policy "(?P<policy>[^"]+)"(?P<shape>| for review| not for review| that is not TOML| whose review is a string)$'))
def policy(workspace, policy, shape):
    """Writes .shampoo/policies/<policy>.toml in the working tree with a text and the shape named."""
    path = workspace / ".shampoo" / "policies" / f"{policy}.toml"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(f"{POLICY_SHAPES[shape]}text = 'The policy {policy}.'\n")


@then("stderr names, one line each and in this order:")
def stderr_names_in_order(result, datatable):
    """Each path is on a line of stderr with its words, after the line of the row before it."""
    lines = result.stderr.splitlines()
    at = -1
    for path, words in datatable[1:]:
        at = next((i for i in range(at + 1, len(lines)) if path in lines[i] and words in lines[i]), None)
        assert at is not None, f"{path} with {words!r} not on a line after the one before it:\n{result.stderr}"


@when('the agent runs "aoni review" with findings that are not JSON', target_fixture="result")
def review_with_non_json(aoni_binary, workspace, environment):
    review = "\n".join(f"{name}: {value}" for name, value in FINDINGS["nit"].items())
    return run_review(aoni_binary, workspace, environment, review)


@when('the agent runs "aoni review" with findings inside a JSON array', target_fixture="result")
def review_with_json_array(aoni_binary, workspace, environment):
    return run_review(aoni_binary, workspace, environment, json.dumps([{"findings": [FINDINGS["nit"]]}]))


@when('the agent runs "aoni review" with an empty JSON object', target_fixture="result")
def review_with_empty_json_object(aoni_binary, workspace, environment):
    return run_review(aoni_binary, workspace, environment, json.dumps({}))


@when(parsers.re(r'the agent runs "aoni review" with a "(?P<severity>[^"]+)" finding'), target_fixture="result")
def review_with_unknown_severity(aoni_binary, workspace, environment, severity):
    review = {"findings": [{**FINDINGS["nit"], "severity": severity}]}
    return run_review(aoni_binary, workspace, environment, json.dumps(review))


@when('the agent runs "aoni review" with a finding without a severity', target_fixture="result")
def review_without_severity(aoni_binary, workspace, environment):
    finding = {name: value for name, value in FINDINGS["nit"].items() if name != "severity"}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(rf'the agent runs "aoni review" with an? {SEVERITY} finding but no (?P<field>\w+)'),
    target_fixture="result",
)
def review_without_field(aoni_binary, workspace, environment, severity, field):
    finding = {name: value for name, value in FINDINGS[severity].items() if name != field}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(rf'the agent runs "aoni review" with an? {SEVERITY} finding but an empty (?P<field>\w+)'),
    target_fixture="result",
)
def review_with_empty_field(aoni_binary, workspace, environment, severity, field):
    finding = {**FINDINGS[severity], field: type(FINDINGS[severity][field])()}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(rf'the agent runs "aoni review" with an? {SEVERITY} finding but (?P<field>\w+) of only white space'),
    target_fixture="result",
)
def review_with_white_space_field(aoni_binary, workspace, environment, severity, field):
    value = FINDINGS[severity][field]
    finding = {**FINDINGS[severity], field: [WHITE_SPACE] if isinstance(value, list) else WHITE_SPACE}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(
        rf'the agent runs "aoni review" with an? {SEVERITY} finding but an item of only white space in (?P<field>\w+)'
    ),
    target_fixture="result",
)
def review_with_white_space_item(aoni_binary, workspace, environment, severity, field):
    finding = {**FINDINGS[severity], field: [*FINDINGS[severity][field], WHITE_SPACE]}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(rf'the agent runs "aoni review" with an? {SEVERITY} finding but (?P<field>\w+) of the wrong type'),
    target_fixture="result",
)
def review_with_field_of_wrong_type(aoni_binary, workspace, environment, severity, field):
    finding = {**FINDINGS[severity], field: 1}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(rf'the agent runs "aoni review" with an? {SEVERITY} finding with an extra (?P<field>\w+)'),
    target_fixture="result",
)
def review_with_extra_field(aoni_binary, workspace, environment, severity, field):
    finding = {**FINDINGS[severity], field: FIELDS_OF_OTHER_SEVERITIES[field]}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


TEXTS = {
    "must": ("evidence", "fix"),
    "task": ("title", "cases"),
    "imo": ("alternative", "tradeoff"),
    "nit": ("fix",),
}


@when(
    parsers.re(
        rf'the agent runs "aoni review" with an? {SEVERITY} finding '
        r'whose (?P<field>\w+) is "(?P<character>[^"]+)" repeated (?P<count>\d+) times'
    ),
    target_fixture="result",
)
def review_with_field_of_length(aoni_binary, workspace, environment, severity, field, character, count):
    """Records FINDINGS[severity] with field made of count characters and each other text of one, so that field
    alone meets the limit of the length of a text (#490). cases holds the text as its one item.
    """
    texts = {name: ["a"] if name == "cases" else "a" for name in TEXTS[severity]}
    text = character * int(count)
    finding = {**FINDINGS[severity], **texts, field: [text] if field == "cases" else text}
    if field == "policy":
        mark_for_review(workspace, [text])
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(
        r'the agent runs "aoni (?P<arguments>[^"]+)" with a reason of "(?P<character>[^"]+)" repeated (?P<count>\d+) times'
    ),
    target_fixture="result",
)
def run_aoni_with_reason_of_length(aoni_binary, workspace, environment, arguments, character, count):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps({"reason": character * int(count)}),
        capture_output=True,
        text=True,
    )


@then(
    parsers.re(
        rf'"aoni next" lists the {SEVERITY} finding with id (?P<finding_id>\d+) disputed because of '
        r'"(?P<character>[^"]+)" repeated (?P<count>\d+) times'
    )
)
def next_lists_finding_disputed_with_reason_of_length(aoni_binary, workspace, environment, severity, finding_id, character, count):
    findings = listed_findings(aoni_binary, workspace, environment)
    assert {"id": int(finding_id), **FINDINGS[severity], "dispute": character * int(count)} in findings, findings


@when('the agent runs "aoni review" with findings in an object', target_fixture="result")
def review_with_findings_in_object(aoni_binary, workspace, environment):
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": FINDINGS["nit"]}))


@when('the agent runs "aoni review" with a finding that is a string', target_fixture="result")
def review_with_finding_as_string(aoni_binary, workspace, environment):
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [FINDINGS["nit"]["fix"]]}))


@when('the agent runs "aoni review" with a finding whose severity is a number', target_fixture="result")
def review_with_severity_as_number(aoni_binary, workspace, environment):
    review = {"findings": [{**FINDINGS["nit"], "severity": 1}]}
    return run_review(aoni_binary, workspace, environment, json.dumps(review))


@when(parsers.re(r'the agent runs "aoni review" with a must finding at (?P<place>.+)'), target_fixture="result")
def review_with_must_finding_at(aoni_binary, workspace, environment, place):
    finding = {**FINDINGS["must"], "at": [PLACES[place](head(workspace, environment))]}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(rf'the agent runs "aoni review" with an? {SEVERITY} finding caused by (?P<cause>.+)'),
    target_fixture="result",
)
def review_with_finding_caused_by(aoni_binary, workspace, environment, severity, cause):
    finding = {**FINDINGS[severity], "caused_by": CAUSES[cause](head(workspace, environment))}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@when(
    parsers.re(rf'the agent runs "aoni review" with an? {SEVERITY} finding that repeats the finding (?P<finding_id>\d+)'),
    target_fixture="result",
)
def review_with_finding_that_repeats(aoni_binary, workspace, environment, severity, finding_id):
    finding = {**FINDINGS[severity], "repeats": int(finding_id)}
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


PLACE = (
    r'(?:line \d+ of "[^"]+"|the removed line \d+ of "[^"]+"'
    r'|(?:the first \d+ characters of )?the commit "[^"]+"(?: in capitals)?|the commit hash "[^"]+"'
    r'|the line \d+ of the body of the commit "[^"]+")'
)

PLACED = rf"{PLACE}(?: and {PLACE})*"


def sha_of(workspace, environment, subject, length, capitals):
    """The hash of the commit titled subject, cut to its first length characters when given, in capitals when asked."""
    sha = commit_titled(workspace, environment, subject)[: int(length) if length else None]
    return sha.upper() if capitals else sha


def placed(workspace, environment, places):
    """Reads places such as 'line 1 of "README.md" and the commit "Initial commit"' as the places of a finding."""
    shapes = (
        (r'line (\d+) of "([^"]+)"', lambda line, file: {"file": file, "line": int(line)}),
        (r'the removed line (\d+) of "([^"]+)"', lambda line, file: {"file": file, "line": int(line), "side": "old"}),
        (
            r'(?:the first (\d+) characters of )?the commit "([^"]+)"( in capitals)?',
            lambda length, subject, capitals: {"commit": sha_of(workspace, environment, subject, length, capitals)},
        ),
        (r'the commit hash "([^"]+)"', lambda sha: {"commit": sha}),
        (
            r'the line (\d+) of the body of the commit "([^"]+)"',
            lambda line, subject: {"commit": commit_titled(workspace, environment, subject), "body-line": int(line)},
        ),
    )
    return [
        next(shape(*matched.groups()) for pattern, shape in shapes if (matched := re.fullmatch(pattern, place)))
        for place in re.findall(PLACE, places)
    ]


@given(parsers.re(rf"the review has found a must finding placed at (?P<places>{PLACED})"))
def review_found_must_finding_placed(aoni_binary, workspace, environment, places):
    finding = {**FINDINGS["must"], "at": placed(workspace, environment, places)}
    result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))
    assert result.returncode == 0, result.stderr


@when(
    parsers.re(
        rf'the agent runs "aoni review" with a must finding placed at (?P<places>{PLACED})'
        rf"(?: caused by (?P<causes>{PLACED}))?(?: that repeats the finding (?P<finding_id>\d+))?"
    ),
    target_fixture="result",
)
def review_with_must_finding_placed(aoni_binary, workspace, environment, places, causes, finding_id):
    finding = {**FINDINGS["must"], "at": placed(workspace, environment, places)}
    if causes:
        finding["caused_by"] = placed(workspace, environment, causes)
    if finding_id:
        finding["repeats"] = int(finding_id)
    return run_review(aoni_binary, workspace, environment, json.dumps({"findings": [finding]}))


@then(parsers.re(rf'"aoni next" lists the must finding with id (?P<finding_id>\d+) placed at (?P<places>{PLACED})'))
def next_lists_must_finding_placed(aoni_binary, workspace, environment, finding_id, places):
    listed = {finding["id"]: finding for finding in listed_findings(aoni_binary, workspace, environment)}
    assert listed[int(finding_id)]["at"] == placed(workspace, environment, places), listed


@when(
    parsers.re(
        rf'the agent runs "aoni review" with a must finding placed at (?P<first>{PLACED}), '
        rf"then one placed at (?P<second>{PLACED})"
    ),
    target_fixture="result",
)
def review_with_two_must_findings_placed(aoni_binary, workspace, environment, first, second):
    review = {
        "findings": [
            {**FINDINGS["must"], "at": placed(workspace, environment, first)},
            {**FINDINGS["must"], "at": placed(workspace, environment, second)},
        ]
    }
    return run_review(aoni_binary, workspace, environment, json.dumps(review))


@when(
    'the agent runs "aoni review" with a task finding, an imo finding and a nit finding',
    target_fixture="result",
)
def review_with_task_imo_and_nit_findings(aoni_binary, workspace, environment):
    review = {"findings": [FINDINGS["task"], FINDINGS["imo"], FINDINGS["nit"]]}
    return run_review(aoni_binary, workspace, environment, json.dumps(review))


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" with human review "(?P<human_review>[^"]+)" on "(?P<path>[^"]+)" '
        r'committed on the branch "(?P<branch>[^"]+)"'
    )
)
def rule_without_check_committed(workspace, environment, rule, human_review, path, branch):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'Changes to {path} need no human review.')}\n"
        f"unchecked = {json.dumps(f'Whether changes to {path} need human review is decided by its paths alone.')}\n"
        f"paths = [{json.dumps(path)}]\n"
        f"human_review = {json.dumps(human_review)}\n"
    )
    for args in (
        ["switch", "-q", branch],
        ["add", "-A"],
        ["commit", "-q", "-m", f"Add the rule {rule}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(
    parsers.parse(
        'a rule "{rule}" with human review "{human_review}" on "{path}" '
        'whose check exits 0 on its first run and {code:d} after committed on the branch "{branch}"'
    )
)
def rule_whose_check_misbehaves_after_first_run_committed(workspace, environment, rule, human_review, path, code, branch):
    check = workspace / ".shampoo" / "checks" / f"{rule}.toml"
    check.parent.mkdir(parents=True, exist_ok=True)
    marker = f".git/{rule}-ran"
    check.write_text(f"command = {json.dumps(f'if [ -e {marker} ]; then exit {code}; fi; touch {marker}')}\n")
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'Changes to {path} follow the review of the rule.')}\n"
        f"check = {json.dumps(rule)}\n"
        f"paths = [{json.dumps(path)}]\n"
        f"human_review = {json.dumps(human_review)}\n"
        f"judge = {RULE_JUDGE}\n"
    )
    for args in (
        ["switch", "-q", branch],
        ["add", "-A"],
        ["commit", "-q", "-m", f"Add the rule {rule}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse("the scope of the change has been agreed with skip_human_review {value}"))
def scope_agreed_with_skip_human_review(aoni_binary, workspace, environment, value):
    result = subprocess.run(
        [str(aoni_binary), "agree"],
        cwd=workspace,
        env=environment,
        input=json.dumps({**AGREED_DECISIONS, "skip_human_review": json.loads(value)}),
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@given("the review has found two must findings")
def review_found_two_must_findings(aoni_binary, workspace, environment):
    """Records a review of two must findings at the line 1 of greeting, then commits the fix of that line, so that a must finding of the next round there is not late (#491)."""
    review = {"findings": [FINDINGS["must"], {**FINDINGS["must"], "evidence": "greet is named after what it wraps"}]}
    result = run_review(aoni_binary, workspace, environment, json.dumps(review))
    assert result.returncode == 0, result.stderr
    fix_must_finding(workspace, environment)


@given(parsers.re(r"the reviews have found a must finding in (?P<count>\d+) rounds?"))
def reviews_found_must_finding(aoni_binary, workspace, environment, count):
    """Records count reviews of one must finding, each followed by a declaration of done, so the change is in AgentReview.

    Each review is followed by a fix of the line the must finding is at, so that neither it nor a must finding of
    the next round at that line is late (#491).
    """
    for _ in range(int(count)):
        result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": [FINDINGS["must"]]}))
        assert result.returncode == 0, result.stderr
        fix_must_finding(workspace, environment)
        result = subprocess.run(
            [str(aoni_binary), "guard", "task"],
            cwd=workspace,
            env=environment,
            capture_output=True,
            text=True,
        )
        assert result.returncode == 0, result.stderr
