import json
import re
import shutil
import socket
import sqlite3
import subprocess
import time
from datetime import datetime, timedelta, timezone

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import (
    AGREED_DECISIONS,
    NAMES,
    REPO_ROOT,
    printed_records,
    run_with_input,
    scope_agreed,
    telemetry_files,
)

scenarios(str(REPO_ROOT / "features" / "telemetry-share.feature"))

SHARED = "refs/aoni/telemetry/"

RECORDED = ("agent-review", "finding-settlement", "finding-dispute", "thread-entry")


def git(directory, environment, *arguments, given=None):
    return subprocess.run(
        ["git", *arguments], cwd=directory, env=environment, input=given, check=True, capture_output=True, text=True
    ).stdout


def bare(workspace, remote):
    """Gives the directory of the bare repository on the disk that stands for the remote.

    It does not hold the name of the remote, so an error of git that gives the URL alone does not name the remote.
    """
    return workspace.parent / f"{remote.encode().hex()}.git"


def other_clone(workspace):
    return workspace.parent / "other"


@given(parsers.parse('the default branch of the remote "{remote}" has the settings'))
def default_branch_has_settings(workspace, environment, remote, docstring):
    maintainer = maintainer_of(workspace, environment, remote)
    settings = maintainer / ".shampoo" / "settings.toml"
    settings.parent.mkdir(exist_ok=True)
    settings.write_text(f"{docstring}\n")
    git(maintainer, environment, "add", "--", ".shampoo/settings.toml")
    git(maintainer, environment, "commit", "-q", "-m", "Change the settings")
    git(maintainer, environment, "push", "-q", "origin", "trunk")
    git(workspace, environment, "fetch", "-q", remote)


@given(parsers.parse('the default branch of the remote "{remote}" has settings that say nothing of telemetry'))
def default_branch_has_other_settings(workspace, environment, remote):
    default_branch_has_settings(workspace, environment, remote, '[orchestrator]\nmerge = "merge"')


@given(parsers.parse('the default branch of the remote "{remote}" has no settings file'))
def default_branch_has_no_settings(workspace, environment, remote):
    maintainer_of(workspace, environment, remote)


def maintainer_of(workspace, environment, remote):
    """Gives a clone of the remote on its default branch, both made here from the first commit of master when they are not there yet."""
    repository = bare(workspace, remote)
    maintainer = workspace.parent / f"maintainer-{remote}"
    if not repository.exists():
        git(workspace.parent, environment, "init", "-q", "--bare", "-b", "trunk", str(repository))
        git(repository, environment, "config", "uploadpack.allowFilter", "true")
        git(workspace, environment, "remote", "add", remote, repository.as_uri())
        git(workspace, environment, "push", "-q", remote, "master:trunk")
        git(workspace.parent, environment, "clone", "-q", repository.as_uri(), str(maintainer))
        git(workspace, environment, "fetch", "-q", remote)
        git(workspace, environment, "remote", "set-head", remote, "trunk")
    return maintainer


@given(parsers.parse('the default branch of the remote "{remote}" shares the telemetry since {day}'))
def default_branch_shares(workspace, environment, remote, day):
    default_branch_has_settings(workspace, environment, remote, f"[telemetry]\nshare-since = {day}")


@given(parsers.parse('another clone of the remote "{remote}"'))
def another_clone(workspace, environment, remote):
    git(workspace.parent, environment, "clone", "-q", bare(workspace, remote).as_uri(), str(other_clone(workspace)))


@given(parsers.parse('another clone of the remote "{remote}", made with "{option}"'))
def another_clone_made_with(workspace, environment, remote, option):
    git(workspace.parent, environment, "clone", "-q", option, bare(workspace, remote).as_uri(), str(other_clone(workspace)))


def agree_scope(aoni_binary, clone, environment, branch):
    """Records the scope of a change on a new branch of the clone, which leaves the records of its Scoping and its Editing."""
    git(clone, environment, "switch", "-q", "-c", branch)
    scope_agreed(aoni_binary, clone, environment)


@given(parsers.parse('the other clone has agreed the scope of a change on the branch "{branch}"'))
def other_clone_agreed(aoni_binary, workspace, environment, branch):
    agree_scope(aoni_binary, other_clone(workspace), environment, branch)


def sync(aoni_binary, clone, environment):
    return subprocess.run(
        [str(aoni_binary), "telemetry", "sync"],
        cwd=clone,
        env=environment,
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
    )


@given('the agent has run "aoni telemetry sync", which passed')
def synced(aoni_binary, workspace, environment):
    result = sync(aoni_binary, workspace, environment)
    assert (result.returncode, result.stdout) == (0, ""), result.stderr


@given('the other clone has run "aoni telemetry sync", which passed')
def other_clone_synced(aoni_binary, workspace, environment):
    synced(aoni_binary, other_clone(workspace), environment)


@given(parsers.parse('the other clone has run "git {arguments}"'))
def other_clone_ran_git(workspace, environment, arguments):
    git(other_clone(workspace), environment, *arguments.split())


@given(
    parsers.parse(
        'a copy of the clone, which has agreed the scope of a change on the branch "{branch}" and shared it'
    )
)
def copy_of_clone(aoni_binary, workspace, environment, branch):
    copy = workspace.parent / "copy"
    shutil.copytree(workspace, copy)
    agree_scope(aoni_binary, copy, environment, branch)
    synced(aoni_binary, copy, environment)


@given(
    parsers.parse(
        '{count:d} clones of the remote "{remote}" that have each agreed the scope of a change have run '
        '"aoni telemetry sync" at the same time'
    ),
    target_fixture="recorded_by_clones",
)
def clones_synced_at_once(aoni_binary, workspace, environment, count, remote):
    """Gives the records each of the clones had before it shared them."""
    clones = [workspace.parent / f"clone-{number}" for number in range(count)]
    for clone in clones:
        git(workspace.parent, environment, "clone", "-q", bare(workspace, remote).as_uri(), str(clone))
        agree_scope(aoni_binary, clone, environment, f"change-of-{clone.name}")
    recorded = [record for clone in clones for record in own_records(aoni_binary, clone, environment)]
    started = [
        subprocess.Popen(
            [str(aoni_binary), "telemetry", "sync"],
            cwd=clone,
            env=environment,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
        )
        for clone in clones
    ]
    ended = [(*process.communicate(timeout=60), process.returncode) for process in started]
    assert ended == [("", "", 0)] * count, ended
    return recorded


@given(parsers.parse('the agent commits as "{name}" of "{address}" in the time zone "{zone}"'))
def agent_commits_as(environment, name, address, zone):
    environment.update(
        {
            "GIT_AUTHOR_NAME": name,
            "GIT_AUTHOR_EMAIL": address,
            "GIT_COMMITTER_NAME": name,
            "GIT_COMMITTER_EMAIL": address,
            "TZ": zone,
        }
    )


def share_by_hand(workspace, environment, remote, name, content):
    """Points a ref of telemetry on the remote at a commit whose one file has the content, written with git alone."""
    repository = bare(workspace, remote)
    blob = git(repository, environment, "hash-object", "-w", "--stdin", given=content).strip()
    day = git(repository, environment, "mktree", given=f"100644 blob {blob}\tby-hand.jsonl\n").strip()
    root = git(repository, environment, "mktree", given=f"040000 tree {day}\t29\n").strip()
    made = git(repository, environment, "commit-tree", "-m", "Add telemetry", root).strip()
    git(repository, environment, "update-ref", f"{SHARED}2026-12/{name}", made)


def refs(repository, environment):
    """Gives the object each ref of the remote points at, by the name of the ref, but for those no telemetry is in.

    These are the default branch and refs/remotes/, which a mirror push of a clone leaves. Any other ref is taken for
    one of telemetry, as telemetry under another name is telemetry too.
    """
    listed = git(repository, environment, "for-each-ref", "--format=%(refname) %(objectname)")
    held = dict(line.split() for line in listed.splitlines())
    return {ref: tip for ref, tip in held.items() if ref != "refs/heads/trunk" and not ref.startswith("refs/remotes/")}


@given(parsers.parse('a clone has shared on the remote "{remote}" the lines'))
def lines_shared(workspace, environment, remote, docstring):
    """Writes them to the ref of a clone of its own, clone-1 for the first and one number more for each after it."""
    names = [ref.rpartition("/")[2] for ref in refs(bare(workspace, remote), environment)]
    last = max((int(name.removeprefix("clone-")) for name in names if name.startswith("clone-")), default=0)
    share_by_hand(workspace, environment, remote, f"clone-{last + 1}", f"{docstring}\n")


@given(
    parsers.parse(
        'somebody has shared on the remote "{remote}" that the change of the branch "{branch}" entered {state}'
    )
)
def entry_shared_by_somebody(aoni_binary, workspace, environment, remote, branch, state):
    """Writes the last record of the change again under an id and with a state of its own, as only this clone knows the change by its id."""
    last = own_records(aoni_binary, workspace, environment)[-1]
    assert last["change"]["branch"] == branch, last
    line = {"at": last["seen-at"], "seq": 1000, "record": {**last, "id": "written-by-hand", "state": state}}
    share_by_hand(workspace, environment, remote, "somebody", json.dumps(line) + "\n")


@given(parsers.parse('somebody has pointed the ref "{ref}" on the remote "{remote}" at a file'))
def ref_pointed_at_file(workspace, environment, ref, remote):
    repository = bare(workspace, remote)
    blob = git(repository, environment, "hash-object", "-w", "--stdin", given="no commit\n").strip()
    git(repository, environment, "update-ref", ref, blob)


@given(parsers.parse('somebody has put a ref with no record in the place of each ref of telemetry on the remote "{remote}"'))
def refs_written_anew(workspace, environment, remote):
    shared = refs(bare(workspace, remote), environment)
    assert shared
    for ref in shared:
        write_anew(workspace, environment, remote, ref)


def write_anew(workspace, environment, remote, ref):
    """Points the ref at a commit with no parent and no file."""
    repository = bare(workspace, remote)
    empty = git(repository, environment, "mktree", given="").strip()
    git(repository, environment, "update-ref", ref, git(repository, environment, "commit-tree", "-m", "x", empty).strip())


@given(
    parsers.parse(
        'the ref of the first of these clones is gone from the remote "{remote}", '
        "and that of the second was written anew with no record"
    )
)
def refs_gone_and_written_anew(workspace, environment, remote):
    git(bare(workspace, remote), environment, "update-ref", "-d", f"{SHARED}2026-12/clone-1")
    write_anew(workspace, environment, remote, f"{SHARED}2026-12/clone-2")


@given(parsers.parse('the remote "{remote}" cannot be reached'))
def remote_unreachable(workspace, remote):
    bare(workspace, remote).rename(workspace.parent / f"{remote}-away")


@given(parsers.parse('the remote "{remote}" refuses every push'))
def remote_refuses(workspace, remote):
    refuse(bare(workspace, remote) / "hooks" / "pre-receive")


@given(parsers.parse('the clone has a hook that refuses every push to the remote "{remote}"'))
def clone_refuses(workspace, remote):
    """git gives the hook the name of the remote as its first argument."""
    refuse(workspace / ".git" / "hooks" / "pre-push", f'[ "$1" = "{remote}" ] || exit 0\n')


def refuse(hook, unless=""):
    hook.parent.mkdir(exist_ok=True)
    hook.write_text(f"#!/bin/sh\n{unless}exit 1\n")
    hook.chmod(0o755)


@given(parsers.parse('the remote "{remote}" does not answer for {seconds:d} seconds'))
def remote_does_not_answer(workspace, environment, remote, seconds):
    """Reaches the remote through an ssh that only sleeps, as a host that takes the connection and says nothing, and leaves a file once asked."""
    git(workspace, environment, "remote", "set-url", remote, "ssh://remote.invalid/owner/aoni.git")
    git(workspace, environment, "config", "core.sshCommand", f"touch '{asked(workspace)}'; sleep {seconds}; exit 1;")


def asked(workspace):
    return workspace.parent / "asked"


@given("no remote has been asked for anything")
@then("no remote has been asked for anything")
def no_remote_asked(workspace):
    assert not asked(workspace).exists()


@given(parsers.parse('the remote "{remote}" answers again'))
def remote_answers_again(workspace, environment, remote):
    git(workspace, environment, "remote", "set-url", remote, bare(workspace, remote).as_uri())
    git(workspace, environment, "config", "--unset", "core.sshCommand")


@given('the agent has started "aoni next", which waits for the remote', target_fixture="waiting")
def next_waits_for_remote(aoni_binary, workspace, environment):
    waiting = subprocess.Popen(
        [str(aoni_binary), "next"],
        cwd=workspace,
        env=environment,
        stdin=subprocess.DEVNULL,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    while not asked(workspace).exists():
        assert waiting.poll() is None, "aoni next has ended without asking the remote"
        time.sleep(0.01)
    yield waiting
    waiting.wait(timeout=60)


@then('"aoni next" still waits for the remote')
def next_still_waits(waiting):
    assert waiting.poll() is None


@given(parsers.parse('the agent has agreed the scope of a change on the branch "{branch}" in another worktree'))
def scope_has_been_agreed_in_another_worktree(aoni_binary, workspace, environment, branch):
    result = scope_agreed_in_another_worktree(aoni_binary, workspace, environment, branch)
    assert result.returncode == 0, result.stderr


@when(
    parsers.parse('the agent agrees the scope of a change on the branch "{branch}" in another worktree'),
    target_fixture="result",
)
def scope_agreed_in_another_worktree(aoni_binary, workspace, environment, branch):
    worktree = workspace.parent / "worktree"
    git(workspace, environment, "worktree", "add", "-q", "-b", branch, str(worktree), "master")
    return run_with_input(aoni_binary, worktree, environment, ["agree"], json.dumps(AGREED_DECISIONS))


@when(parsers.parse('the agent runs "aoni {arguments}", which ends within {seconds:d} seconds'), target_fixture="result")
def run_that_ends_within(aoni_binary, workspace, environment, arguments, seconds):
    return subprocess.run(
        [str(aoni_binary), *arguments.split()],
        cwd=workspace,
        env=environment,
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
        timeout=seconds,
    )


def lines_held(repository, environment):
    """Gives the lines of every file in the tree of the last commit of each ref of the remote, by ref.

    A file that an earlier ref holds too is left out, as a clone that goes on under a new name takes its files along.
    One a ref holds twice is given twice.
    """
    seen = set()
    held = {}
    for ref in refs(repository, environment):
        assert re.fullmatch(rf"{SHARED}\d{{4}}-\d{{2}}/[^/]+", ref), ref
        earlier = frozenset(seen)
        held[ref] = []
        numbers = {}
        for entry in git(repository, environment, "ls-tree", "-r", ref).splitlines():
            meta, path = entry.split("\t")
            blob = meta.split()[2]
            day, file = path.split("/")
            numbers[day] = numbers.get(day, 0) + 1
            assert re.fullmatch(r"\d{2}", day) and file == f"{numbers[day]:04d}.jsonl", path
            seen.add(blob)
            if blob not in earlier:
                content = git(repository, environment, "cat-file", "blob", blob)
                assert content.endswith("\n"), content
                held[ref] += [json.loads(line) for line in content.splitlines()]
    return held


def remote_lines(workspace, environment, remote):
    held = lines_held(bare(workspace, remote), environment)
    for ref, lines in held.items():
        assert all(sorted(line) == ["at", "record", "seq"] for line in lines), lines
        ids = [line["record"]["id"] for line in lines]
        assert len(set(ids)) == len(ids), f"{ref} holds a record twice: {lines}"
    return [line for lines in held.values() for line in lines]


def own_records(aoni_binary, clone, environment):
    """Gives the records aoni telemetry prints in the clone."""
    return printed_records(printed(aoni_binary, clone, environment))


def printed(aoni_binary, clone, environment):
    result = subprocess.run(
        [str(aoni_binary), "telemetry"], cwd=clone, env=environment, capture_output=True, text=True
    )
    assert result.returncode == 0, result.stderr
    return result


def in_order(records):
    return sorted(json.dumps(record) for record in records)


@given(parsers.parse('the remote "{remote}" holds the records "aoni telemetry" prints, once each'))
@then(parsers.parse('the remote "{remote}" holds the records "aoni telemetry" prints, once each'))
def remote_holds_records_once(aoni_binary, workspace, environment, remote):
    """Compares the records whole, with their keys in the order they are written."""
    shared = [line["record"] for line in remote_lines(workspace, environment, remote)]
    records = own_records(aoni_binary, workspace, environment)
    assert records
    assert in_order(shared) == in_order(records)


@then(parsers.parse('the remote "{remote}" holds the records "aoni telemetry" prints'))
def remote_holds_records(aoni_binary, workspace, environment, remote):
    shared = {json.dumps(line["record"]) for line in remote_lines(workspace, environment, remote)}
    records = own_records(aoni_binary, workspace, environment)
    assert records
    assert shared == {json.dumps(record) for record in records}


@then(parsers.parse('"aoni telemetry sync" exits 2 and tells of the remote "{remote}"'))
def sync_fails(aoni_binary, workspace, environment, remote):
    result = sync(aoni_binary, workspace, environment)
    assert (result.returncode, result.stdout) == (2, ""), result.stderr
    assert remote in result.stderr, result.stderr


@then(
    parsers.parse(
        'the remote "{remote}" holds the records "aoni telemetry" prints, once each, '
        'after "aoni telemetry sync" once nothing is in the way'
    )
)
def remote_holds_records_later(aoni_binary, workspace, environment, remote):
    away = workspace.parent / f"{remote}-away"
    if away.exists():
        away.rename(bare(workspace, remote))
    (bare(workspace, remote) / "hooks" / "pre-receive").unlink(missing_ok=True)
    (workspace / ".git" / "hooks" / "pre-push").unlink(missing_ok=True)
    synced(aoni_binary, workspace, environment)
    remote_holds_records_once(aoni_binary, workspace, environment, remote)


@given(parsers.parse('the remote "{remote}" holds no telemetry'))
@then(parsers.parse('the remote "{remote}" holds no telemetry'))
def remote_holds_none(workspace, environment, remote):
    assert refs(bare(workspace, remote), environment) == {}


@then("the clone holds no ref of telemetry")
def clone_holds_none(workspace, environment):
    """Looks for any ref but those of branches, of remotes and of the changes aoni keeps."""
    held = git(workspace, environment, "for-each-ref", "--format=%(refname)").split()
    assert [ref for ref in held if not ref.startswith(("refs/heads/", "refs/remotes/", "refs/aoni/changes/"))] == [], held


@then(parsers.parse('a new clone of the remote "{remote}" holds no telemetry in its refs or its files'))
def new_clone_holds_none(workspace, environment, remote):
    clone = workspace.parent / "new"
    git(workspace.parent, environment, "clone", "-q", bare(workspace, remote).as_uri(), str(clone))
    git(clone, environment, "fetch", "-q")
    held = git(clone, environment, "for-each-ref", "--format=%(refname)").split()
    assert held == ["refs/heads/trunk", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk"], held
    files = {str(path.relative_to(clone)) for path in clone.rglob("*") if path.is_file() and ".git" not in path.parts}
    assert files == {"greeting", ".shampoo/settings.toml"}, files


@given(parsers.parse('the telemetry on the remote "{remote}" has been noted'), target_fixture="noted_refs")
def telemetry_noted(workspace, environment, remote):
    noted = refs(bare(workspace, remote), environment)
    assert noted
    return noted


@then(parsers.parse('the telemetry on the remote "{remote}" is what was noted'))
def telemetry_is_noted(workspace, environment, remote, noted_refs):
    assert refs(bare(workspace, remote), environment) == noted_refs


@then(parsers.parse('the refs of the telemetry noted on the remote "{remote}" are as they were'))
def noted_refs_unchanged(workspace, environment, remote, noted_refs):
    held = refs(bare(workspace, remote), environment)
    assert {ref: held.get(ref) for ref in noted_refs} == noted_refs


@then(parsers.parse('the telemetry on the remote "{remote}" is what was noted and one file more'))
def telemetry_has_one_file_more(workspace, environment, remote, noted_refs):
    """Reads the one ref, whose commit comes after the noted one."""
    repository = bare(workspace, remote)
    ((ref, before),) = noted_refs.items()
    held = refs(repository, environment)
    assert list(held) == [ref], held
    assert git(repository, environment, "rev-parse", f"{ref}^").strip() == before
    earlier, later = [set(git(repository, environment, "ls-tree", "-r", tip).splitlines()) for tip in (before, ref)]
    assert earlier < later and len(later - earlier) == 1, (earlier, later)


@then(parsers.parse('the remote "{remote}" was sent telemetry once'))
def sent_once(workspace, environment, remote):
    repository = bare(workspace, remote)
    ((ref, _),) = refs(repository, environment).items()
    assert git(repository, environment, "rev-list", "--count", ref).strip() == "1"


@then(parsers.parse('the remote "{remote}" holds the telemetry in {count:d} ref'))
def telemetry_in_refs(workspace, environment, remote, count):
    held = refs(bare(workspace, remote), environment)
    assert len(held) == count, held


@then(parsers.parse('the remote "{remote}" holds the records these clones had, once each'))
def remote_holds_records_of_clones(workspace, environment, remote, recorded_by_clones):
    assert recorded_by_clones
    assert in_order(line["record"] for line in remote_lines(workspace, environment, remote)) == in_order(recorded_by_clones)


def numbered(records):
    """Gives the line each record is shared in, for records of one clone in the order it recorded them, all there are."""
    return [{"at": time_of(record), "seq": place, "record": record} for place, record in enumerate(records, start=1)]


def time_of(record):
    """Gives the time the record comes by, as telemetry.feature states it for its kind."""
    if record["type"] == "check-run":
        return record["started-at"]
    return record["recorded-at" if record["type"] in RECORDED else "seen-at"]


@then(
    parsers.parse(
        'each record on the remote "{remote}" has the time it comes by and its place in the order "aoni telemetry" prints'
    )
)
def records_numbered(aoni_binary, workspace, environment, remote):
    """The commands ran one after another, so the order of the times is that of the recording."""
    lines = sorted(remote_lines(workspace, environment, remote), key=lambda line: line["seq"])
    assert lines == numbered(own_records(aoni_binary, workspace, environment))


@then(parsers.re(rf'the records on the remote "(?P<remote>[^"]+)" are of the kinds {NAMES}'))
def records_of_kinds(workspace, environment, remote, names):
    kinds = {line["record"]["type"] for line in remote_lines(workspace, environment, remote)}
    assert kinds == set(re.findall(r'"([^"]+)"', names)), kinds


@given(parsers.parse('the records of the last hour are from "{moment}"'))
def records_are_from(workspace, environment, moment):
    """Gives every time of the last hour in the telemetry that moment, as a scenario cannot wait for another day.

    A time is known by its value, in milliseconds since 1970, not by the names of the tables and their columns.
    """
    database, _ = telemetry_files(workspace, environment)
    now = datetime.now(timezone.utc)
    since, until, given_time = (
        round(at.timestamp() * 1000) for at in (now - timedelta(hours=1), now, datetime.fromisoformat(moment))
    )
    changed = 0
    store = sqlite3.connect(database)
    with store:
        for (table,) in store.execute("SELECT name FROM sqlite_master WHERE type = 'table'").fetchall():
            for column in [described[1] for described in store.execute(f'PRAGMA table_info("{table}")')]:
                changed += store.execute(
                    f'UPDATE "{table}" SET "{column}" = ? WHERE typeof("{column}") = \'integer\' AND "{column}" BETWEEN ? AND ?',
                    (given_time, since, until),
                ).rowcount
    store.close()
    assert changed


@then(
    parsers.parse(
        'the remote "{remote}" holds the records "aoni telemetry" prints from "{moment}" on, once each, '
        "with their places among all it prints"
    )
)
def remote_holds_records_from(aoni_binary, workspace, environment, remote, moment):
    lines = numbered(own_records(aoni_binary, workspace, environment))
    later = [line for line in lines if line["at"] >= moment]
    assert later and later != lines, lines
    assert sorted(remote_lines(workspace, environment, remote), key=lambda line: line["seq"]) == later


@then(parsers.parse('nothing in the telemetry on the remote "{remote}" contains "{text}"'))
def telemetry_does_not_contain(workspace, environment, remote, text):
    """Reads the names of the refs and all they reach: the commits, the trees with their paths and the files."""
    repository = bare(workspace, remote)
    held = refs(repository, environment)
    assert held
    reached = git(repository, environment, "rev-list", "--objects", *held.values())
    commits = git(repository, environment, "log", "--format=raw", *held.values())
    lines = "".join(json.dumps(line) for line in remote_lines(workspace, environment, remote))
    for content in (" ".join(held), reached, commits, lines):
        assert text not in content, content


@then(parsers.parse('nothing in the telemetry on the remote "{remote}" contains the name of the machine'))
def telemetry_does_not_name_machine(workspace, environment, remote):
    telemetry_does_not_contain(workspace, environment, remote, socket.gethostname())


@then(
    parsers.parse(
        'nothing in the telemetry on the remote "{remote}" contains the name of the change in the refs of aoni '
        'on the branch "{branch}"'
    )
)
def telemetry_does_not_name_change_as_refs(workspace, environment, remote, branch):
    """Reads <change> from refs/aoni/changes/<branch>/<change>/, whose refs are of one change."""
    prefix = f"refs/aoni/changes/{branch}/"
    kept = git(workspace, environment, "for-each-ref", "--format=%(refname)", prefix).split()
    (change,) = {ref.removeprefix(prefix).split("/")[0] for ref in kept}
    telemetry_does_not_contain(workspace, environment, remote, change)


def states_of(records, branch):
    """Gives the states recorded of the changes of the branch, in the order of the records."""
    return [record["state"] for record in records if record["type"] == "state-entry" and record["change"]["branch"] == branch]


@then(parsers.re(rf'the states recorded of the branch "(?P<branch>[^"]+)" are {NAMES}'))
def states_recorded_of(result, branch, names):
    assert states_of(printed_records(result), branch) == re.findall(r'"([^"]+)"', names), result.stdout


@then(parsers.re(rf'"aoni telemetry" prints the states {NAMES} of the branch "(?P<branch>[^"]+)"'))
def states_printed_of(aoni_binary, workspace, environment, names, branch):
    records = own_records(aoni_binary, workspace, environment)
    assert states_of(records, branch) == re.findall(r'"([^"]+)"', names), records


@then(parsers.parse('"aoni telemetry" prints no record of the branch "{branch}"'))
def no_record_printed_of(aoni_binary, workspace, environment, branch):
    records = own_records(aoni_binary, workspace, environment)
    assert [record for record in records if record["change"]["branch"] == branch] == [], records


@then(
    parsers.re(
        rf'the states recorded in the telemetry on the remote "(?P<remote>[^"]+)" for the branch "(?P<branch>[^"]+)" are {NAMES}'
    )
)
def states_shared_of(workspace, environment, remote, branch, names):
    lines = sorted(remote_lines(workspace, environment, remote), key=lambda line: (line["at"], line["seq"]))
    assert states_of([line["record"] for line in lines], branch) == re.findall(r'"([^"]+)"', names), lines


@then('stdout is what "aoni telemetry" prints in the other clone')
def stdout_is_that_of_other_clone(aoni_binary, workspace, environment, result):
    assert result.stdout == printed(aoni_binary, other_clone(workspace), environment).stdout


@then("stdout is")
def stdout_is(result, docstring):
    assert result.stdout == f"{docstring}\n", result.stdout
