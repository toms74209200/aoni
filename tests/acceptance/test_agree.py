import json
import subprocess

from pytest_bdd import parsers, scenarios, when

from conftest import AGREED_DECISIONS, REASONS, REPO_ROOT, WHITE_SPACE

scenarios(str(REPO_ROOT / "features" / "agree.feature"))


@when(parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions'), target_fixture="result")
def run_aoni_with_decisions(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(AGREED_DECISIONS),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions and why and why_not'),
    target_fixture="result",
)
def run_aoni_with_reasons(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps({**AGREED_DECISIONS, **REASONS}),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions but no {key}'),
    target_fixture="result",
)
def run_aoni_without_decision(aoni_binary, workspace, environment, arguments, key):
    decisions = {name: value for name, value in AGREED_DECISIONS.items() if name != key}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions but an empty {key}'),
    target_fixture="result",
)
def run_aoni_with_empty_decision(aoni_binary, workspace, environment, arguments, key):
    decisions = {**AGREED_DECISIONS, key: type({**AGREED_DECISIONS, **REASONS}[key])()}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with input that is not JSON'), target_fixture="result")
def run_aoni_with_non_json(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input="\n".join(f"{name}: {value}" for name, value in AGREED_DECISIONS.items()),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions inside a JSON array'),
    target_fixture="result",
)
def run_aoni_with_json_array(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps([AGREED_DECISIONS]),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions but {key} as {shape}'),
    target_fixture="result",
)
def run_aoni_with_decision_of_wrong_type(aoni_binary, workspace, environment, arguments, key, shape):
    value = {**AGREED_DECISIONS, **REASONS}[key]
    decisions = {**AGREED_DECISIONS, key: {"a list": [value], "a string": value[0], "null": None}[shape]}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions but {key} holding an empty item'),
    target_fixture="result",
)
def run_aoni_with_empty_item(aoni_binary, workspace, environment, arguments, key):
    decisions = {**AGREED_DECISIONS, key: [*AGREED_DECISIONS[key], ""]}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions but {key} of only white space'),
    target_fixture="result",
)
def run_aoni_with_white_space_decision(aoni_binary, workspace, environment, arguments, key):
    decisions = {**AGREED_DECISIONS, key: WHITE_SPACE}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions but an item of only white space in {key}'),
    target_fixture="result",
)
def run_aoni_with_white_space_item(aoni_binary, workspace, environment, arguments, key):
    decisions = {**AGREED_DECISIONS, key: [*AGREED_DECISIONS[key], WHITE_SPACE]}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with the agreed decisions and skip_human_review {value}'),
    target_fixture="result",
)
def run_aoni_with_skip_human_review(aoni_binary, workspace, environment, arguments, value):
    decisions = {**AGREED_DECISIONS, "skip_human_review": json.loads(value)}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(decisions),
        capture_output=True,
        text=True,
    )
