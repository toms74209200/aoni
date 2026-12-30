import json
import re
import shutil
import sqlite3
import subprocess
import time
from datetime import datetime, timedelta, timezone

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import (
    AGREED_DECISIONS,
    NAMES,
    REPO_ROOT,
    SHARED,
    bare,
    git,
    in_order,
    other_clone,
    own_records,
    printed,
    ref_pointed_at_file,
    refs,
    remote_holds_records_once,
    remote_lines,
    run_with_input,
    scope_agreed,
    share_as_next_clone,
    share_by_hand,
    states_of,
    sync,
    synced,
    telemetry_does_not_contain,
    telemetry_files,
    write_anew,
)

scenarios(str(REPO_ROOT / "features" / "telemetry-share.feature"))

RECORDED = ("agent-review", "finding-settlement", "finding-dispute", "thread-entry")


def agree_scope(aoni_binary, clone, environment, branch):
    """Records the scope of a change on a new branch of the clone, which leaves the records of its Scoping and its Editing."""
    git(clone, environment, "switch", "-q", "-c", branch)
    scope_agreed(aoni_binary, clone, environment)


@given(parsers.parse('the other clone has agreed the scope of a change on the branch "{branch}"'))
def other_clone_agreed(aoni_binary, workspace, environment, branch):
    agree_scope(aoni_binary, other_clone(workspace), environment, branch)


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


@given(parsers.parse('a clone has shared on the remote "{remote}" the lines'))
def lines_shared(workspace, environment, remote, docstring):
    share_as_next_clone(workspace, environment, remote, [f"{docstring}\n"])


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
    share_by_hand(workspace, environment, remote, "somebody", [json.dumps(line) + "\n"])


def point_at(workspace, environment, remote, ref, what):
    if what == "a new commit with no parent and no file":
        write_anew(workspace, environment, remote, ref)
    elif what == "a file":
        ref_pointed_at_file(workspace, environment, ref, remote)
    elif what == "a tag of a file":
        ref_pointed_at_file(workspace, environment, ref, remote)
        repository = bare(workspace, remote)
        file = git(repository, environment, "rev-parse", ref).strip()
        tag = f"object {file}\ntype blob\ntag x\ntagger x <x> 1 +0000\n\nx\n"
        git(repository, environment, "update-ref", ref, git(repository, environment, "mktag", given=tag).strip())
    else:
        raise ValueError(what)


@given(
    parsers.parse(
        'the ref "{ref}" on the remote "{remote}" points at its commits again, with one more that adds the lines'
    )
)
def ref_goes_on(workspace, environment, ref, remote, pointed_before, docstring):
    repository = bare(workspace, remote)
    (first,) = git(repository, environment, "ls-tree", f"{pointed_before}:29").splitlines()
    blob = git(repository, environment, "hash-object", "-w", "--stdin", given=f"{docstring}\n").strip()
    day = git(repository, environment, "mktree", given=f"{first}\n100644 blob {blob}\t0002.jsonl\n").strip()
    root = git(repository, environment, "mktree", given=f"040000 tree {day}\t29\n").strip()
    made = git(repository, environment, "commit-tree", "-m", "Add telemetry", "-p", pointed_before, root).strip()
    git(repository, environment, "update-ref", ref, made)


@given(parsers.parse('somebody has pointed each ref of telemetry on the remote "{remote}" at {what}'))
def refs_pointed(workspace, environment, remote, what):
    shared = refs(bare(workspace, remote), environment)
    assert shared
    for ref in shared:
        point_at(workspace, environment, remote, ref, what)


@given(
    parsers.parse(
        'the ref of the first of these clones is gone from the remote "{remote}", and that of the second points at {what}'
    )
)
def refs_gone_and_pointed(workspace, environment, remote, what):
    git(bare(workspace, remote), environment, "update-ref", "-d", f"{SHARED}2026-12/clone-1")
    point_at(workspace, environment, remote, f"{SHARED}2026-12/clone-2", what)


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


@then(parsers.parse('a new clone of the remote "{remote}" holds no telemetry in its refs or its files'))
def new_clone_holds_none(workspace, environment, remote):
    clone = workspace.parent / "new"
    git(workspace.parent, environment, "clone", "-q", bare(workspace, remote).as_uri(), str(clone))
    git(clone, environment, "fetch", "-q")
    held = git(clone, environment, "for-each-ref", "--format=%(refname)").split()
    assert held == ["refs/heads/trunk", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk"], held
    files = {str(path.relative_to(clone)) for path in clone.rglob("*") if path.is_file() and ".git" not in path.parts}
    assert files == {"greeting", ".shampoo/settings.toml"}, files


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

    A time is known by its value, as the records tell it, not by the names of the tables and their columns.
    """
    database, _ = telemetry_files(workspace, environment)
    now = datetime.now(timezone.utc)
    since, until = (f"{at:%Y-%m-%dT%H:%M:%S}.{at.microsecond // 1000:03}Z" for at in (now - timedelta(hours=1), now))

    def moved(text):
        return re.sub(r"\d{4}-\d\d-\d\dT[\d:.]+Z", lambda at: moment if since <= at[0] <= until else at[0], text)

    changed = 0
    store = sqlite3.connect(database)
    store.create_function("moved", 1, moved)
    with store:
        for (table,) in store.execute("SELECT name FROM sqlite_master WHERE type = 'table'").fetchall():
            for column in [described[1] for described in store.execute(f'PRAGMA table_info("{table}")')]:
                changed += store.execute(
                    f'UPDATE "{table}" SET "{column}" = moved("{column}") '
                    f'WHERE typeof("{column}") = \'text\' AND "{column}" <> moved("{column}")'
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


@then('"aoni telemetry" prints')
def telemetry_prints(aoni_binary, workspace, environment, docstring):
    assert printed(aoni_binary, workspace, environment).stdout == f"{docstring}\n"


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
