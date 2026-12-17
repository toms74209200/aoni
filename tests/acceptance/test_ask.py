import json
import subprocess

from pytest_bdd import parsers, scenarios, when

from conftest import ANSWER, QUESTION, REPO_ROOT, WHITE_SPACE

scenarios(str(REPO_ROOT / "features" / "ask.feature"))


@when(parsers.parse('the agent runs "aoni {arguments}" with a question'), target_fixture="result")
def run_aoni_with_question(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(QUESTION),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with a question but no {key}'), target_fixture="result")
def run_aoni_with_question_without_part(aoni_binary, workspace, environment, arguments, key):
    question = {name: value for name, value in QUESTION.items() if name != key}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(question),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with an answer'), target_fixture="result")
def run_aoni_with_answer(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(ANSWER),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with a question but an empty {key}'),
    target_fixture="result",
)
def run_aoni_with_question_with_empty_part(aoni_binary, workspace, environment, arguments, key):
    question = {**QUESTION, key: ""}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(question),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with an empty answer'), target_fixture="result")
def run_aoni_with_empty_answer(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps({**ANSWER, "answer": ""}),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with a question but {key} of only white space'),
    target_fixture="result",
)
def run_aoni_with_question_with_white_space_part(aoni_binary, workspace, environment, arguments, key):
    question = {**QUESTION, key: WHITE_SPACE}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(question),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with an answer of only white space'), target_fixture="result")
def run_aoni_with_white_space_answer(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps({**ANSWER, "answer": WHITE_SPACE}),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with an empty JSON object'), target_fixture="result")
def run_aoni_with_empty_object(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps({}),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with a question that is not JSON'), target_fixture="result")
def run_aoni_with_non_json_question(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input="\n".join(f"{name}: {value}" for name, value in QUESTION.items()),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with an answer that is not JSON'), target_fixture="result")
def run_aoni_with_non_json_answer(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input="\n".join(f"{name}: {value}" for name, value in ANSWER.items()),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with a question inside a JSON array'), target_fixture="result")
def run_aoni_with_question_in_array(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps([QUESTION]),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with an answer inside a JSON array'), target_fixture="result")
def run_aoni_with_answer_in_array(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps([ANSWER]),
        capture_output=True,
        text=True,
    )


@when(
    parsers.parse('the agent runs "aoni {arguments}" with a question but {key} of the wrong type'),
    target_fixture="result",
)
def run_aoni_with_question_part_of_wrong_type(aoni_binary, workspace, environment, arguments, key):
    question = {**QUESTION, key: [QUESTION[key]]}
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps(question),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with an answer of the wrong type'), target_fixture="result")
def run_aoni_with_answer_of_wrong_type(aoni_binary, workspace, environment, arguments):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps({**ANSWER, "answer": [ANSWER["answer"]]}),
        capture_output=True,
        text=True,
    )


CHOICES = {
    "an unknown choice": "restart",
    "a null choice": None,
    "a choice of the wrong type": ["rescope"],
}


@when(parsers.parse('the agent runs "aoni {arguments}" with an answer to {choice}'), target_fixture="result")
def run_aoni_with_answer_to_choice(aoni_binary, workspace, environment, arguments, choice):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps({**ANSWER, "choice": choice}),
        capture_output=True,
        text=True,
    )


@when(parsers.parse('the agent runs "aoni {arguments}" with an answer with {choice}'), target_fixture="result")
def run_aoni_with_answer_with_choice(aoni_binary, workspace, environment, arguments, choice):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        input=json.dumps({**ANSWER, "choice": CHOICES[choice]}),
        capture_output=True,
        text=True,
    )
