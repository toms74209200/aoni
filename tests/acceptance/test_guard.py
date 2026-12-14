from pytest_bdd import given, parsers, scenarios, then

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
    configuration = workspace / ".aoni" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('a check "{name}" that prints "{output}" and exits {code:d}'))
def check_that_prints_and_exits(workspace, name, output, code):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text(f"#!/bin/sh\necho '{output}'\nexit {code}\n")
    script.chmod(0o755)
    configuration = workspace / ".aoni" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(f'command = "scripts/{name}.sh"\n')


@given(parsers.parse('a check "{name}" whose configuration {malformation}'))
def check_with_malformed_configuration(workspace, name, malformation):
    script = workspace / "scripts" / f"{name}.sh"
    script.parent.mkdir(exist_ok=True)
    script.write_text("#!/bin/sh\nexit 0\n")
    script.chmod(0o755)
    configuration = workspace / ".aoni" / "checks" / f"{name}.toml"
    configuration.parent.mkdir(parents=True, exist_ok=True)
    configuration.write_text(MALFORMED_CONFIGURATIONS[malformation].format(command=f"scripts/{name}.sh"))


@then(parsers.parse('stderr contains "{text}"'))
def stderr_contains(result, text):
    assert text in result.stderr
