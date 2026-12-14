import json
import subprocess

from pytest_bdd import parsers, scenarios, when

from conftest import FINDINGS, REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "review.feature"))

SEVERITY = r"(?P<severity>must|task|imo|nit)"

FIELDS_OF_OTHER_SEVERITIES = {
    "title": "Greet the user when no name is given",
    "fix": "Spell greeting in the help",
    "evidence": "greet wraps fmt.Println and is called once",
}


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
