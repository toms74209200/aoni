import subprocess
import tempfile

from pytest_bdd import parsers, scenarios, then, when

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "help.feature"))


@when(parsers.parse('the agent runs "aoni {arguments}" leaving stdin open'), target_fixture="result")
def run_aoni_leaving_stdin_open(aoni_binary, workspace, environment, arguments):
    with tempfile.TemporaryFile("w+") as stdout, tempfile.TemporaryFile("w+") as stderr:
        process = subprocess.Popen(
            [str(aoni_binary), *arguments.split()],
            cwd=workspace,
            env=environment,
            stdin=subprocess.PIPE,
            stdout=stdout,
            stderr=stderr,
            text=True,
        )
        try:
            process.wait(timeout=10)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()
        process.stdin.close()
        stdout.seek(0)
        stderr.seek(0)
        return subprocess.CompletedProcess(process.args, process.returncode, stdout.read(), stderr.read())


@then(parsers.parse('stdout contains "{text}"'))
def stdout_contains(result, text):
    assert text in result.stdout, result.stdout


@then("stderr is empty")
def stderr_is_empty(result):
    assert result.stderr == "", result.stderr
