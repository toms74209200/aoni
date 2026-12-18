import json
import re
import subprocess

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import REPO_ROOT, changed_files, commit, pull_request, write_fake_gh

scenarios(str(REPO_ROOT / "features" / "guard.feature"))

MALFORMED_CONFIGURATIONS = {
    "is not TOML": "command: {command}\n",
    "has no command": 'size = "small"\n',
    "has an empty command": 'command = ""\n',
    "has a command of the wrong type": 'command = ["{command}"]\n',
    "has a size other than small, medium or large": 'command = "{command}"\nsize = "huge"\n',
    "has a size of the wrong type": 'command = "{command}"\nsize = 1\n',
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


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task) for paths "(?P<paths>[^"]+)"'
        r' with check "(?P<check>[^"]+)"'
    )
)
def rule_guarding_transition_for_paths(workspace, rule, transition, paths, check):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        f"paths = [{json.dumps(paths)}]\n"
        f"judge = {TASK_FAILURE_JUDGE}\n"
    )


@given(parsers.parse('the working tree committed on the branch "{branch}"'))
def working_tree_committed(workspace, environment, branch):
    for args in (
        ["switch", "-q", branch],
        ["add", "-A"],
        ["commit", "-q", "-m", "Commit the working tree"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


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
    parsers.parse(
        'a rule "{rule}" guarding task with check "{check}" whose judge prints "{output}" to stderr and exits {code:d}'
    )
)
def rule_with_judge_command_printing_to_stderr(workspace, rule, check, output, code):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The judge of the check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f"judge = {{ command = {json.dumps(f"echo '{output}' >&2; exit {code}")}, exit = {{ 1 = \"task-failure\", other = \"workflow-failure\" }} }}\n"
    )


@given(
    parsers.parse(
        'a rule "{rule}" guarding task with check "{check}" whose judge exits {code:d} mapped to "{outcome}" while other codes are "{other}"'
    )
)
def rule_with_judge_command_mapping(workspace, rule, check, code, outcome, other):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The judge of the check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f"judge = {{ command = {json.dumps(f'exit {code}')}, exit = {{ {code} = {json.dumps(outcome)}, other = {json.dumps(other)} }} }}\n"
    )


@given(parsers.parse('a rule "{rule}" guarding task with check "{check}" whose judge command does not exist'))
def rule_whose_judge_command_does_not_exist(workspace, rule, check):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The judge of the check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f"judge = {{ command = {json.dumps('scripts/judge.sh')}, exit = {{ 1 = \"task-failure\", other = \"workflow-failure\" }} }}\n"
    )


@given(parsers.parse('a rule "{rule}" guarding task with check "{check}" whose judge command is not executable'))
def rule_whose_judge_command_is_not_executable(workspace, rule, check):
    script = workspace / "scripts" / "judge.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text("#!/bin/sh\nexit 0\n")
    script.chmod(0o644)
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The judge of the check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f"judge = {{ command = {json.dumps('scripts/judge.sh')}, exit = {{ 1 = \"task-failure\", other = \"workflow-failure\" }} }}\n"
    )


@given(
    parsers.parse(
        'a rule "{rule}" guarding task with check "{check}" whose judge prints "{output}" and is killed by a signal'
    )
)
def rule_whose_judge_shell_is_killed(workspace, rule, check, output):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The judge of the check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task"]\n'
        f"judge = {{ command = {json.dumps(f"echo '{output}'; kill -9 $$")}, exit = {{ 1 = \"task-failure\", other = \"workflow-failure\" }} }}\n"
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
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task) with check "(?P<check>[^"]+)"'
        r" and (?P<counts>(?:budget|stop|exceptions) = .+)"
    )
)
def rule_with_counts(workspace, rule, transition, check, counts):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        f"judge = {TASK_FAILURE_JUDGE}\n"
        f"{counts}\n"
    )


@given(parsers.parse('a rule "{rule}" guarding task and edit with check "{check}"'))
def rule_guarding_task_and_edit(workspace, rule, check):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        'transitions = ["task", "edit"]\n'
        f"judge = {TASK_FAILURE_JUDGE}\n"
    )


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding task and (?P<transition>edit|pr|milestone) with check "(?P<check>[^"]+)"'
        r" and (?P<counts>(?:budget|stop) = .+)"
    )
)
def rule_guarding_two_transitions_with_counts(workspace, rule, transition, check, counts):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f'transitions = ["task", {json.dumps(transition)}]\n'
        f"judge = {TASK_FAILURE_JUDGE}\n"
        f"{counts}\n"
    )


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task)(?: for paths "(?P<paths>[^"]+)")?'
        r' with check "(?P<check>[^"]+)" judging exit (?P<code>\d+)'
        r' as (?:a charge to its budget|"(?P<judgment>[^"]+)"), with (?P<counts>(?:budget|stop) = .+)'
    )
)
def rule_judging_exit_with_counts(workspace, rule, transition, paths, check, code, judgment, counts):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} charges the budget of this rule.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        + (f"paths = [{json.dumps(paths)}]\n" if paths else "")
        + f'judge = {{ exit = {{ {code} = {json.dumps(judgment or "budget")}, other = "workflow-failure" }} }}\n'
        f"{counts}\n"
    )


@given(parsers.parse('a check "{name}" that writes {lines:d} lines to "{path}" and exits {code:d}'))
def check_that_writes_exceptions(workspace, name, lines, path, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    writes = "".join(f"echo 'exception {line}' >> '{path}'\n" for line in range(1, lines + 1))
    script.write_text(f"#!/bin/sh\nmkdir -p \"$(dirname '{path}')\"\n: > '{path}'\n{writes}exit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(
    parsers.parse('a check "{name}" that writes {lines:d} lines and {empty:d} empty lines to "{path}" and exits {code:d}')
)
def check_that_writes_exceptions_and_empty_lines(workspace, name, lines, empty, path, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    writes = "".join(f"echo 'exception {line}' >> '{path}'\n" for line in range(1, lines + 1))
    blanks = "".join(f"echo >> '{path}'\n" for _ in range(empty))
    script.write_text(f"#!/bin/sh\nmkdir -p \"$(dirname '{path}')\"\n: > '{path}'\n{writes}{blanks}exit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.re(r'"(?P<path>[^"]+)" holds (?P<lines>\d+) lines? in the working tree'))
def file_holding_lines(workspace, path, lines):
    target = workspace / path
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text("".join(f"exception {line}\n" for line in range(1, int(lines) + 1)))


@given(
    parsers.re(
        r'a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task) for paths "(?P<paths>[^"]+)"'
        r' with check "(?P<check>[^"]+)" and (?P<exceptions>exceptions = .+)'
    )
)
def rule_guarding_transition_for_paths_with_exceptions(workspace, rule, transition, paths, check, exceptions):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        f"paths = [{json.dumps(paths)}]\n"
        f"judge = {TASK_FAILURE_JUDGE}\n"
        f"{exceptions}\n"
    )


@given(parsers.parse('a check "{name}" that records that it ran, writes {lines:d} lines to "{path}" and exits {code:d}'))
def check_that_records_and_writes_exceptions(workspace, name, lines, path, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    writes = "".join(f"echo 'exception {line}' >> '{path}'\n" for line in range(1, lines + 1))
    script.write_text(
        f"#!/bin/sh\necho {name} >> .git/checks-ran\nmkdir -p \"$(dirname '{path}')\"\n: > '{path}'\n{writes}exit {code}\n"
    )
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('git ignores "{pattern}"'))
def git_ignores(workspace, pattern):
    (workspace / ".gitignore").write_text(f"{pattern}\n")


@given(parsers.parse('a rule "{rule}" without a check'))
def rule_without_check(workspace, rule):
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        'rule = "A black-box test uses the product only as its users do."\n'
        'unchecked = "Whether a test uses the product as its users do is intent, which no check reads."\n'
    )


@given(parsers.parse('a check "{name}" that needs "{need}" and records that it ran'))
def check_that_needs_and_records(workspace, name, need):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "echo {name} >> .git/checks-ran"\nneeds = [{json.dumps(need)}]\n')


@given(parsers.parse('a check "{name}" that needs "{need}", prints "{output}" and exits {code:d}'))
def check_that_needs_prints_and_exits(workspace, name, need, output, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\necho '{output}'\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\nneeds = [{json.dumps(need)}]\n')


STOPS = {
    "[workflow-failure]": {
        "settings": "[workflow-failure]\nstop = { violations = 1, runs = 1 }\n",
        "script": "exit 2\n",
        "check": "",
        "rule": "",
    },
    "its exceptions": {
        "settings": "",
        "script": "mkdir -p out/exceptions\n"
        + "".join(f"echo 'exception {line}' >> out/exceptions/{{check}}.txt\n" for line in range(1, 5))
        + "exit 0\n",
        "check": "",
        "rule": 'exceptions = {{ file = "out/exceptions/{check}.txt" }}\n',
    },
    "its time budget": {
        "settings": "[test-sizes.small]\nmax-seconds = 1\n\n[time-budget]\nstop = { violations = 1, runs = 1 }\n",
        "script": "sleep 2\nexit 0\n",
        "check": 'size = "small"\n',
        "rule": "",
    },
}


@given(
    parsers.re(
        r'a check "(?P<check>[^"]+)" whose run reaches the stop of (?P<stop>.+)'
        r' under a rule "(?P<rule>[^"]+)" guarding (?P<transition>edit|task)'
    )
)
def check_reaching_stop(workspace, environment, check, stop, rule, transition):
    settings = STOPS[stop]["settings"]
    if settings:
        path = workspace / ".shampoo" / "settings.toml"
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(settings)
        for args in (
            ["add", "--", str(path)],
            ["commit", "-q", "-m", "Add the settings"],
        ):
            subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    script = workspace / "scripts" / f"{check}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text("#!/bin/sh\n" + STOPS[stop]["script"].format(check=check))
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{check}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{check}.sh"\n' + STOPS[stop]["check"])
    configuration = workspace / ".shampoo" / "rules" / f"{rule}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(
        f"rule = {json.dumps(f'The check {check} passes.')}\n"
        f"check = {json.dumps(check)}\n"
        f"transitions = [{json.dumps(transition)}]\n"
        f"judge = {TASK_FAILURE_JUDGE}\n" + STOPS[stop]["rule"].format(check=check)
    )


@then(parsers.parse("the checks ran in the order {names}"))
def checks_ran_in_order(workspace, names):
    assert (workspace / ".git" / "checks-ran").read_text().split() == re.findall(r'"([^"]+)"', names)


@then(parsers.parse('the check "{name}" has not run'))
def check_has_not_run(workspace, name):
    record = workspace / ".git" / "checks-ran"
    assert name not in (record.read_text().split() if record.exists() else [])


@given(parsers.parse('a check "{name}" that prints "{output}" and exits {code:d} with size "{size}"'))
def check_of_size(workspace, name, size, output, code):
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f"command = {json.dumps(f'echo {output}; exit {code}')}\nsize = {json.dumps(size)}\n")


@given(
    parsers.parse(
        'a check "{name}" that sleeps {seconds:d} seconds, prints "{output}" and exits {code:d} with size "{size}"'
    )
)
def check_that_sleeps(workspace, name, seconds, output, code, size):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\nsleep {seconds}\necho '{output}'\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\nsize = {json.dumps(size)}\n')


@given(parsers.parse('a check "{name}" that sleeps {seconds:d} seconds, prints "{output}" and exits {code:d}'))
def check_that_sleeps_without_size(workspace, name, seconds, output, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\nsleep {seconds}\necho '{output}'\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


SHAMPOO_RULES = {
    "acceptance-tests": """\
rule = "A commit that changes scenario content changes no production code."
check = "scenario-commit"
transitions = ["pr"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "black-box-dependencies": """\
rule = "A black-box test uses the product only as its users do, through its public interfaces."
unchecked = "Whether a test uses the product as its users do is intent, which no check reads from the test's code."
""",
    "comments": """\
rule = "Comments are prohibited in all code, test code included."
check = "comments"
transitions = ["edit", "task", "pr"]
paths = ["**.go", "scripts/check-comments.sh", "tools/**", "scripts/list-files.sh"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "commit-message": """\
rule = "Every commit message follows docs/development.md §3.2."
check = "commit-message"
transitions = ["pr"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "coverage": """\
rule = "The share of pure code does not drop more than one standard deviation below the base's."
check = "small-tests"
transitions = ["pr"]
paths = ["**.go", "go.mod", "go.sum", "scripts/judge-coverage.sh", "scripts/coverage-baseline.txt"]
judge = { command = "scripts/judge-coverage.sh <base> out/small.cover", exit = { 3 = "budget", other = "workflow-failure" } }
budget = { violations = 2, runs = 20 }
""",
    "lint": """\
rule = "The code passes golangci-lint with .golangci.yml."
check = "lint"
transitions = ["edit", "task", "pr"]
paths = ["**.go", "go.mod", "go.sum", "scripts/lint.sh", "scripts/golangci-lint.sh", ".golangci.yml"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
exceptions = { file = "out/exceptions/lint.txt" }
""",
    "mocks": """\
rule = "Mocks are prohibited. Fakes stand in for what has side effects."
check = "lint"
transitions = ["edit", "task", "pr"]
paths = ["**.go", "go.mod", "go.sum", "scripts/lint.sh", "scripts/golangci-lint.sh", ".golangci.yml"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "no-edits-on-default-branch": """\
rule = "No edit happens on the default branch."
check = "no-edits-on-default-branch"
transitions = ["edit", "task"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "prohibited-functions": """\
rule = '''
Each of these is prohibited as a function, and is written inline where it is used:
- A bundle of statements wrapped for readability'''
check = "functions"
transitions = ["edit", "task", "pr"]
paths = ["**.go", "scripts/check-functions.sh", "tools/**", "scripts/list-files.sh"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "regressions": """\
rule = "Every scenario with a matching @sha and no @skip passes."
check = "acceptance"
transitions = ["task", "pr"]
paths = ["**.go", "go.mod", "go.sum", "tests/acceptance/**"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "side-effects": """\
rule = "Side effects, as defined by test sizes, are statements in the packages designated for them."
check = "small-tests"
transitions = ["edit", "task", "pr"]
paths = ["**.go", "go.mod", "go.sum", "scripts/trace-exec.sh", "scripts/judge-side-effects.sh"]
judge = { command = "scripts/judge-side-effects.sh out/traces", exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "small-test-coverage": """\
rule = "Small-test coverage of the code outside the side-effect packages is at least 95%."
check = "small-tests"
transitions = ["task", "pr"]
paths = ["**.go", "go.mod", "go.sum", "scripts/judge-small-test-coverage.sh", "scripts/side-effect-packages.txt"]
judge = { command = "scripts/judge-small-test-coverage.sh out/small.cover", exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
    "small-tests": """\
rule = "Every small test passes."
check = "small-tests"
transitions = ["edit", "task", "pr"]
paths = ["**.go", "go.mod", "go.sum", "scripts/test-small.sh", "scripts/trace-exec.sh"]
judge = { exit = { 1 = "task-failure", other = "workflow-failure" } }
""",
}

SHAMPOO_CHECKS = {
    "acceptance": 'command = "scripts/test-acceptance.sh"\nsize = "medium"\n',
    "comments": 'command = "scripts/check-comments.sh"\nsize = "small"\n',
    "commit-message": 'command = "scripts/check-commit.sh --rev <commit>"\nsize = "small"\n',
    "functions": 'command = "scripts/check-functions.sh"\nsize = "small"\n',
    "lint": 'command = "scripts/lint.sh"\nsize = "small"\n',
    "no-edits-on-default-branch": (
        'command = "scripts/brief.sh scripts/check-no-edits-on-default-branch.sh"\nsize = "small"\n'
    ),
    "scenario-commit": 'command = "scripts/check-scenario-commit.sh --rev <commit>"\nsize = "small"\n',
    "small-tests": 'command = "scripts/test-small.sh"\nsize = "small"\n',
}

SHAMPOO_SCRIPTS = (
    "brief.sh",
    "check-comments.sh",
    "check-commit.sh",
    "check-functions.sh",
    "check-no-edits-on-default-branch.sh",
    "check-scenario-commit.sh",
    "judge-coverage.sh",
    "judge-side-effects.sh",
    "judge-small-test-coverage.sh",
    "lint.sh",
    "test-acceptance.sh",
    "test-small.sh",
)


SHAMPOO_SCRIPT_BODIES = {
    "lint.sh": "#!/bin/sh\nmkdir -p out/exceptions\n: > out/exceptions/lint.txt\nexit 0\n",
}


@given("rules and checks in the shapes of aoni's own .shampoo/ whose checks and judges pass")
def shampoo_shapes(workspace):
    for name, text in SHAMPOO_RULES.items():
        configuration = workspace / ".shampoo" / "rules" / f"{name}.toml"
        configuration.parent.mkdir(parents=True, exist_ok=True)
        configuration.write_text(text)
    for name, text in SHAMPOO_CHECKS.items():
        configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
        configuration.parent.mkdir(parents=True, exist_ok=True)
        configuration.write_text(text)
    for name in SHAMPOO_SCRIPTS:
        script = workspace / "scripts" / name
        script.parent.mkdir(exist_ok=True)
        script.write_text(SHAMPOO_SCRIPT_BODIES.get(name, "#!/bin/sh\nexit 0\n"))
        script.chmod(0o755)


@given(parsers.re(r"declaring done has failed (?P<count>\d+) times?"))
def declaring_done_failed(aoni_binary, workspace, environment, count):
    for _ in range(int(count)):
        result = subprocess.run(
            [str(aoni_binary), "guard", "task"],
            cwd=workspace,
            env=environment,
            capture_output=True,
            text=True,
        )
        assert result.returncode != 0, result.stdout


@given(parsers.parse('a check "{name}" that records that it ran, prints "{output}" and exits {code:d}'))
def check_that_records_prints_and_exits(workspace, name, output, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\necho {name} >> .git/checks-ran\necho '{output}'\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".shampoo" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.re(r"the edit checks have (?P<outcome>passed|failed|misbehaved)"))
def edit_checks_ran(aoni_binary, workspace, environment, outcome):
    result = subprocess.run(
        [str(aoni_binary), "guard", "edit"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == {"passed": 0, "failed": 1, "misbehaved": 2}[outcome], result.stderr


@given(parsers.re(r"the edit checks have (?P<outcome>failed|misbehaved) on (?P<count>\d+) edits?"))
def edit_checks_ran_on_edits(aoni_binary, workspace, environment, outcome, count):
    for edit in range(int(count)):
        (workspace / "main.go").write_text(f"edit {edit}\n")
        result = subprocess.run(
            [str(aoni_binary), "guard", "edit"],
            cwd=workspace,
            env=environment,
            capture_output=True,
            text=True,
        )
        assert result.returncode == {"failed": 1, "misbehaved": 2}[outcome], result.stderr


@given(
    parsers.re(
        r"the edit checks have (?P<outcome>written more exceptions than the limit|reached a stop)"
    )
)
def edit_checks_moved_to_stuck(aoni_binary, workspace, environment, outcome):
    result = subprocess.run(
        [str(aoni_binary), "guard", "edit"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode in (1, 2), result.stderr
    assert {"written more exceptions than the limit": "exceptions", "reached a stop": "stop"}[outcome] in result.stderr, (
        result.stderr
    )
    assert "Stuck" in result.stderr, result.stderr


@then("stderr is empty")
def stderr_is_empty(result):
    assert result.stderr == ""


@given(parsers.parse('the pull request of the branch "{branch}" is open'))
def pull_request_open(fake_gh, workspace, environment, branch):
    commits = [commit(workspace, environment, "HEAD~"), commit(workspace, environment)]
    write_fake_gh(fake_gh, [pull_request(branch, "OPEN", commits, files=changed_files(workspace, environment))])
