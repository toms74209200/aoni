import subprocess
import time

from pytest_bdd import given, parsers, scenarios, then

from conftest import REPO_ROOT

scenarios(str(REPO_ROOT / "features" / "approve.feature"))

STAGED_CONTENT = "Hello\n"
CHANGED_CONTENT = "Hello, world\n"


@given(parsers.parse('a file "{name}" staged and then changed in the working tree'))
def file_staged_then_changed(workspace, environment, name):
    (workspace / name).write_text(STAGED_CONTENT)
    subprocess.run(["git", "add", name], cwd=workspace, env=environment, check=True, capture_output=True)
    (workspace / name).write_text(CHANGED_CONTENT)


@given(parsers.parse('an untracked file "{name}"'))
def untracked_file(workspace, name):
    (workspace / name).write_text("Greet the user by name\n")


@then(parsers.parse('the index still stages "{name}" as it was staged'))
def index_still_stages(workspace, environment, name):
    staged = subprocess.run(
        ["git", "diff", "--cached", "--name-only"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.splitlines()
    content = subprocess.run(
        ["git", "show", f":{name}"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout
    assert staged == [name]
    assert content == STAGED_CONTENT


@then(parsers.parse('"{name}" is still untracked'))
def still_untracked(workspace, environment, name):
    untracked = subprocess.run(
        ["git", "ls-files", "--others", "--exclude-standard"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.splitlines()
    assert name in untracked


@given("the last two commits on the branch have been squashed into one")
def last_two_commits_squashed(workspace, environment):
    for args in (
        ["reset", "-q", "--soft", "HEAD~2"],
        ["commit", "-q", "-m", "Squash the last two commits"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given(parsers.parse('the branch has been rebased onto "{base}" with every commit rewritten'))
def branch_rebased_rewriting_commits(workspace, environment, base):
    """Rebases the branch with git rebase --force-rebase a minute later, so each commit is made again with a new hash."""
    before = branch_head(workspace, environment)
    later = {**environment, "GIT_COMMITTER_DATE": f"{int(time.time()) + 60} +0000"}
    subprocess.run(
        ["git", "rebase", "-q", "--force-rebase", base], cwd=workspace, env=later, check=True, capture_output=True
    )
    assert branch_head(workspace, environment) != before


def branch_head(workspace, environment):
    return subprocess.run(
        ["git", "rev-parse", "HEAD"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()


@given("the commit the branch points at is recorded", target_fixture="recorded_head")
def branch_head_recorded(workspace, environment):
    return branch_head(workspace, environment)


@then("the branch still points at the recorded commit")
def branch_still_points_at_recorded(workspace, environment, recorded_head):
    assert branch_head(workspace, environment) == recorded_head
