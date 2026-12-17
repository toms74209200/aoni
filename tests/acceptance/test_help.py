from pytest_bdd import parsers, scenarios, then

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "help.feature"))


@then(parsers.parse('stdout contains "{text}"'))
def stdout_contains(result, text):
    assert text in result.stdout, result.stdout


@then("stderr is empty")
def stderr_is_empty(result):
    assert result.stderr == "", result.stderr
