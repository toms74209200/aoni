import json
import re
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "guard.feature"))

MALFORMED_CONFIGURATIONS = {
    "is not TOML": "command: {command}\n",
    "has no command": 'size = "small"\n',
    "has an empty command": 'command = ""\n',
    "has a command of the wrong type": 'command = ["{command}"]\n',
}


@given(parsers.parse('a check "{name}" that exits {code:d}'))
def check_that_exits(workspace, name, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('a check "{name}" that prints "{output}" and exits {code:d}'))
def check_that_prints_and_exits(workspace, name, output, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\necho '{output}'\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('a check "{name}" whose configuration {malformation}'))
def check_with_malformed_configuration(workspace, name, malformation):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text("#!/bin/sh\nexit 0\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(MALFORMED_CONFIGURATIONS[malformation].format(command=f"scripts/{name}.sh"))


@given(parsers.parse('a check "{name}" whose command is "{command}"'))
def check_with_command(workspace, name, command):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f"command = {json.dumps(command)}\n")


@given(parsers.parse('a check "{name}" whose command does not exist'))
def check_whose_command_does_not_exist(workspace, name):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('a check "{name}" whose command is not executable'))
def check_whose_command_is_not_executable(workspace, name):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text("#!/bin/sh\nexit 0\n")
    script.chmod(0o644)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('a check "{name}" that prints "{output}" and exits {code:d} when run from the root of the repository'))
def check_that_fails_in_root(workspace, name, output, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\nif [ -e .git ]; then\n  echo '{output}'\n  exit {code}\nfi\nexit 0\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@when(parsers.parse('the agent runs "aoni {arguments}" from a subdirectory of the repository'), target_fixture="result")
def run_aoni_from_subdirectory(aoni_binary, workspace, environment, arguments):
    subdirectory = workspace / "src"
    subdirectory.mkdir()
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=subdirectory,
        env=environment,
        capture_output=True,
        text=True,
    )


TASK_FAILURE_JUDGE = '{ exit = { 1 = "task-failure", other = "workflow-failure" } }'


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task|pr|milestone) with check "(?P<check>[^"]+)"'
    )
)
def rule_guarding_transition(workspace, rule, transition, check):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        f"judge = {TASK_FAILURE_JUDGE}\n"
    )


@given(parsers.parse('a rule "{rule}" guarding task for paths "{paths}" with check "{check}"'))
def rule_guarding_task_for_paths(workspace, rule, paths, check):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f"paths = [{json.dumps(paths)}]\n"
        f"judge = {TASK_FAILURE_JUDGE}\n"
    )


@given(
    parsers.parse(
        'a rule "{rule}" guarding task with check "{check}" whose judge prints "{output}" and exits {code:d}'
    )
)
def rule_with_judge_command(workspace, rule, check, output, code):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The judge of the check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f"judge = {{ command = {json.dumps(f'echo {output}; exit {code}')}, exit = {{ 1 = \"task-failure\", other = \"workflow-failure\" }} }}\n"
    )


@given(
    parsers.parse('a rule "{rule}" guarding task with check "{check}" judging exit {code:d} as a charge to its budget')
)
def rule_charging_budget(workspace, rule, check, code):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} charges the budget of this rule.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f'judge = {{ exit = {{ {code} = "budget", other = "workflow-failure" }} }}\n'
    )


@given(
    parsers.re(r'a rule "(?P<rule>[^"]+)" guarding task with check "(?P<check>[^"]+)" and (?P<counts>(?:budget|stop|exceptions) = .+)')
)
def rule_with_counts(workspace, rule, check, counts):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f"judge = {TASK_FAILURE_JUDGE}\n"
        f"{counts}\n"
    )


@given(parsers.parse('a rule "{rule}" without a check'))
def rule_without_check(workspace, rule):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        'rule = "A black-box test uses the product only as its users do."\n'
        'unchecked = "Whether a test uses the product as its users do is intent, which no check reads."\n'
    )


@given(parsers.parse('a check "{name}" that records that it ran'))
def check_that_records(workspace, name):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "echo {name} >> .git/checks-ran"\n')


@given(parsers.parse('a check "{name}" that needs "{need}" and records that it ran'))
def check_that_needs_and_records(workspace, name, need):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "echo {name} >> .git/checks-ran"\nneeds = [{json.dumps(need)}]\n')


@then(parsers.parse("the checks ran in the order {names}"))
def checks_ran_in_order(workspace, names):
    assert (workspace / ".git" / "checks-ran").read_text().split() == re.findall(r'"([^"]+)"', names)


@then(parsers.parse('the check "{name}" has run once'))
def check_ran_once(workspace, name):
    assert (workspace / ".git" / "checks-ran").read_text().split() == [name]


@given(parsers.parse('a check "{name}" that prints "{output}" and exits {code:d} with size "{size}"'))
def check_of_size(workspace, name, size, output, code):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f"command = {json.dumps(f'echo {output}; exit {code}')}\nsize = {json.dumps(size)}\n")
