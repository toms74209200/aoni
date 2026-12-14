import json
import subprocess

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


@given(parsers.parse('a file "{name}" ignored by .gitignore'))
def ignored_file(workspace, name):
    (workspace / ".gitignore").write_text(f"{name}\n")
    (workspace / name).write_text("built\n")


@given(parsers.parse('a file "{name}" matching .gitignore committed with "git add -f" and then changed in the working tree'))
def force_added_ignored_file(workspace, environment, name):
    (workspace / ".gitignore").write_text(f"{name}\n")
    (workspace / name).write_text(STAGED_CONTENT)
    for args in (
        ["add", "-f", name],
        ["commit", "-q", "-m", f"Add {name}"],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)
    (workspace / name).write_text(CHANGED_CONTENT)


@given(parsers.parse('a file "{name}" matching .gitignore staged with "git add -f" and then changed in the working tree'))
def force_staged_ignored_file(workspace, environment, name):
    (workspace / ".gitignore").write_text(f"{name}\n")
    (workspace / name).write_text(STAGED_CONTENT)
    subprocess.run(["git", "add", "-f", name], cwd=workspace, env=environment, check=True, capture_output=True)
    (workspace / name).write_text(CHANGED_CONTENT)


@given(parsers.parse('a file "{name}" matching .gitignore committed with "git add -f" and then untracked with "git rm --cached"'))
def force_added_then_untracked_ignored_file(workspace, environment, name):
    (workspace / ".gitignore").write_text(f"{name}\n")
    (workspace / name).write_text(STAGED_CONTENT)
    for args in (
        ["add", "-f", name],
        ["commit", "-q", "-m", f"Add {name}"],
        ["rm", "-q", "--cached", name],
    ):
        subprocess.run(["git", *args], cwd=workspace, env=environment, check=True, capture_output=True)


@given("the change has been approved")
def change_approved(aoni_binary, workspace, environment):
    result = subprocess.run(
        [str(aoni_binary), "approve"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr


@then('"aoni next" reports as "approval" the tree of the working tree')
def next_reports_approval(aoni_binary, workspace, environment):
    own_index = {**environment, "GIT_INDEX_FILE": str(workspace.parent / "approval-index")}
    subprocess.run(["git", "add", "-A"], cwd=workspace, env=own_index, check=True, capture_output=True)
    tree = subprocess.run(
        ["git", "write-tree"],
        cwd=workspace,
        env=own_index,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    assert json.loads(result.stdout)["approval"] == tree


@then(parsers.parse('the approval holds "{name}" as it is in the working tree'))
def approval_holds(aoni_binary, workspace, environment, name):
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    approval = json.loads(result.stdout)["approval"]
    content = subprocess.run(
        ["git", "show", f"{approval}:{name}"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert content.returncode == 0, content.stderr
    assert content.stdout == (workspace / name).read_text()


@then(parsers.parse('the approval does not hold "{name}"'))
def approval_does_not_hold(aoni_binary, workspace, environment, name):
    result = subprocess.run(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 0, result.stderr
    approval = json.loads(result.stdout)["approval"]
    entries = subprocess.run(
        ["git", "ls-tree", "--name-only", approval, "--", name],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.splitlines()
    assert (workspace / name).exists()
    assert entries == []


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


@then(parsers.parse('the branch "{branch}" still points at the commit it was created from'))
def branch_still_at_creation(workspace, environment, branch):
    reflog = subprocess.run(
        ["git", "log", "--walk-reflogs", "--format=%H", f"refs/heads/{branch}", "--"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.splitlines()
    tip = subprocess.run(
        ["git", "rev-parse", f"refs/heads/{branch}"],
        cwd=workspace,
        env=environment,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    assert reflog == [tip]
