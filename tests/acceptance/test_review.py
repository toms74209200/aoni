import json
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import FINDINGS, REPO_ROOT, RULE_JUDGE

scenarios(str(REPO_ROOT / "features" / "review.feature"))

SEVERITY = r"(?P<severity>must|task|imo|nit)"

FIELDS_OF_OTHER_SEVERITIES = {
    "title": "Greet the user when no name is given",
    "fix": "Spell greeting in the help",
    "evidence": "greet wraps fmt.Println and is called once",
}


PLACES = {
    "a line": lambda commit: {"file": "greeting.go", "line": 1},
    "a removed line": lambda commit: {"file": "greeting.go", "line": 1, "side": "old"},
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


def run_review(aoni_binary, workspace, environment, review):
    return subprocess.run(
        [str(aoni_binary), "review"],
        cwd=workspace,
        env=environment,
        input=review,
        capture_output=True,
        text=True,
    )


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
    'the agent runs "aoni review" with a task finding, an imo finding and a nit finding',
    target_fixture="result",
)
def review_with_task_imo_and_nit_findings(aoni_binary, workspace, environment):
    review = {"findings": [FINDINGS["task"], FINDINGS["imo"], FINDINGS["nit"]]}
    return run_review(aoni_binary, workspace, environment, json.dumps(review))


def listed_findings(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout)["findings"]


@then(parsers.re(rf'"aoni next" lists the {SEVERITY} finding with id (?P<finding_id>\d+) unsettled'))
def next_lists_unsettled_finding(aoni_binary, workspace, environment, severity, finding_id):
    findings = listed_findings(aoni_binary, workspace, environment)
    assert {"id": int(finding_id), **FINDINGS[severity]} in findings, findings


@given(parsers.re(rf"the review has found an? {SEVERITY} finding"))
def review_found_finding(aoni_binary, workspace, environment, severity):
    result = run_review(aoni_binary, workspace, environment, json.dumps({"findings": [FINDINGS[severity]]}))
    assert result.returncode == 0, result.stderr


@given(parsers.re(r"the review has found an? (?P<first>must|imo) finding and a nit finding"))
def review_found_finding_and_nit_finding(aoni_binary, workspace, environment, first):
    review = {"findings": [FINDINGS[first], FINDINGS["nit"]]}
    result = run_review(aoni_binary, workspace, environment, json.dumps(review))
    assert result.returncode == 0, result.stderr


@given(parsers.re(r"the finding (?P<finding_id>\d+) has been settled as (?P<resolution>accepted|declined)"))
def finding_settled(aoni_binary, workspace, environment, finding_id, resolution):
    result = subprocess.run(
        [str(aoni_binary), "review", "--resolve", finding_id, resolution],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@then(
    parsers.re(
        rf'"aoni next" lists the {SEVERITY} finding with id (?P<finding_id>\d+) settled as (?P<resolution>accepted|declined)'
    )
)
def next_lists_settled_finding(aoni_binary, workspace, environment, severity, finding_id, resolution):
    findings = listed_findings(aoni_binary, workspace, environment)
    assert {"id": int(finding_id), **FINDINGS[severity], "resolution": resolution} in findings, findings


@then(parsers.re(rf'"aoni next" lists only the {SEVERITY} finding with id (?P<finding_id>\d+) unsettled'))
def next_lists_only_unsettled_finding(aoni_binary, workspace, environment, severity, finding_id):
    findings = listed_findings(aoni_binary, workspace, environment)
    assert findings == [{"id": int(finding_id), **FINDINGS[severity]}], findings


@given(
    parsers.parse(
        'a rule "{rule}" with human review "{human_review}" on "{path}" '
        'whose check needs "{need}" and applies once it has run committed on the branch "{branch}"'
    )
)
def rule_needing_check_committed(workspace, environment, rule, human_review, path, need, branch):
    check = workspace / ".shampoo" / "checks" / f"{rule}.toml"
    check.parent.mkdir(parents=True, exist_ok=True)
    check.write_text(f'command = "test -f .git/checks-ran"\nneeds = [{json.dumps(need)}]\n')
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'Changes to {path} need no human review.')}\n"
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


@given("the record of the checks that ran has been removed")
def record_of_checks_removed(workspace):
    (workspace / ".git" / "checks-ran").unlink()


@given(
    parsers.parse(
        'a rule "{rule}" with human review "{human_review}" on "{path}" '
        'that applies until its check breaks committed on the branch "{branch}"'
    )
)
def rule_until_check_breaks_committed(workspace, environment, rule, human_review, path, branch):
    check = workspace / ".shampoo" / "checks" / f"{rule}.toml"
    check.parent.mkdir(parents=True, exist_ok=True)
    check.write_text(f'command = "test ! -f .git/broken-{rule} || sh .git/broken-{rule}"\n')
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'Changes to {path} need no human review.')}\n"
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


@given(parsers.parse('the check of the rule "{rule}" has broken, printing "{output}" and exiting {code:d}'))
def check_of_rule_broken(workspace, rule, output, code):
    (workspace / ".git" / f"broken-{rule}").write_text(f"echo '{output}'\nexit {code}\n")
