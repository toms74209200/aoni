from pytest_bdd import given, parsers, scenarios, then

from conftest import REPO_ROOT, build_release

scenarios(str(REPO_ROOT / "features" / "version.feature"))


@given(parsers.parse('aoni built as the release "{tag}"'), target_fixture="aoni_binary")
def aoni_built_as_release(tmp_path, tag):
    return build_release(tmp_path, tag)


@then(parsers.parse('stdout is "{text}"'))
def stdout_is(result, text):
    assert result.stdout == text + "\n", result.stdout
