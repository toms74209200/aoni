import subprocess

from pytest_bdd import parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "help.feature"))


@when(parsers.parse('the agent runs "aoni {arguments}" leaving stdin open'), target_fixture="result")
def run_aoni_leaving_stdin_open(aoni_binary, workspace, environment, arguments):
    process = subprocess.Popen(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    try:
        process.wait(timeout=10)
    except subprocess.TimeoutExpired:
        process.kill()
    stdout, stderr = process.communicate()
    return subprocess.CompletedProcess(process.args, process.returncode, stdout, stderr)


@then(parsers.parse('stdout contains "{text}"'))
def stdout_contains(result, text):
    assert text in result.stdout, result.stdout


@then("stderr is empty")
def stderr_is_empty(result):
    assert result.stderr == "", result.stderr
