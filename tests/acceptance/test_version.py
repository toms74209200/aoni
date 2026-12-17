import subprocess

from pytest_bdd import given, parsers, scenarios, then

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "version.feature"))


@given(parsers.parse('aoni built as the release "{tag}"'), target_fixture="aoni_binary")
def aoni_built_as_release(tmp_path, tag):
    """Builds aoni as a release sets its version: the tag given to the linker as internal/cli.Version."""
    binary = tmp_path / "aoni-release"
    subprocess.run(
        ["go", "build", "-cover", "-ldflags", f"-X github.com/toms74209200/aoni/internal/cli.Version={tag}", "-o", str(binary), "."],
        cwd=REPO_ROOT,
        check=True,
    )
    return binary


@then(parsers.parse('stdout is "{text}"'))
def stdout_is(result, text):
    assert result.stdout == text + "\n", result.stdout


@then("stderr is empty")
def stderr_is_empty(result):
    assert result.stderr == "", result.stderr
