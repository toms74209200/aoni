import json
import os
import re
import shutil
import sqlite3
import subprocess
from datetime import datetime, timezone

from pytest_bdd import given, parsers, scenarios, then, when

from conftest import (
    REPO_ROOT,
    SHARED,
    bare,
    git,
    other_clone,
    printed,
    ref_pointed_at_file,
    refs,
    refuse,
    share_as_next_clone,
    share_by_hand,
    telemetry_files,
    write_anew,
)

scenarios(str(REPO_ROOT / "features" / "telemetry-archive.feature"))

ONE_MB = 1_000_000


def running_month():
    return datetime.now(timezone.utc).strftime("%Y-%m")


def archive(aoni_binary, clone, environment):
    return subprocess.run(
        [str(aoni_binary), "telemetry", "archive"],
        cwd=clone,
        env=environment,
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
    )


@given('the agent has run "aoni telemetry archive", which passed')
@then('"aoni telemetry archive" then passes')
def archived(aoni_binary, workspace, environment):
    result = archive(aoni_binary, workspace, environment)
    assert (result.returncode, result.stdout) == (0, ""), result.stderr


@given('the other clone has run "aoni telemetry archive", which passed')
def other_clone_archived(aoni_binary, workspace, environment):
    archived(aoni_binary, other_clone(workspace), environment)


@given(parsers.parse('a clone has shared on the remote "{remote}" in the month "{month}" the lines'))
def lines_shared_in_month(workspace, environment, remote, month, docstring):
    share_as_next_clone(workspace, environment, remote, [f"{docstring}\n"], month)


@given(
    parsers.parse(
        'a clone has shared on the remote "{remote}" in the month "{month}" the lines, with no line break after the last'
    )
)
def lines_shared_without_last_break(workspace, environment, remote, month, docstring):
    share_as_next_clone(workspace, environment, remote, [docstring], month)


@given(parsers.parse('a clone has shared on the remote "{remote}" in the running month the lines'))
def lines_shared_in_running_month(workspace, environment, remote, docstring):
    share_as_next_clone(workspace, environment, remote, [f"{docstring}\n"], running_month())


@given(parsers.parse('{count:d} clones have each shared a record on the remote "{remote}" in the month "{month}"'))
def many_refs_shared(workspace, environment, count, remote, month):
    """Writes the refs with one git fast-import, as thousands of commands take too long."""
    stream = ""
    for number in range(count):
        content = line(f"of-{number}", month, 0)
        stream += (
            f"commit {SHARED}{month}/clone-{number + 1}\ncommitter aoni <> 0 +0000\ndata 0\n"
            f"M 100644 inline 29/0001.jsonl\ndata {len(content)}\n{content}\n"
        )
    git(bare(workspace, remote), environment, "fast-import", "--quiet", given=stream)


@given(
    parsers.parse(
        'somebody has put the archive "{name}" of the month "{month}" on the remote "{remote}" with the lines'
    )
)
def archive_put(workspace, environment, name, month, remote, docstring):
    share_by_hand(workspace, environment, remote, name, [f"{docstring}\n"], month)


@given(
    parsers.parse('the refs of telemetry on the remote "{remote}" have been copied to the remote "{other}"')
)
def refs_copied(workspace, environment, remote, other):
    git(bare(workspace, remote), environment, "push", "-q", str(bare(workspace, other)), f"{SHARED}*:{SHARED}*")


@given(parsers.parse('the remote "{remote}" still has the telemetry noted'))
def still_as_noted(workspace, environment, remote, noted_refs):
    assert refs(bare(workspace, remote), environment) == noted_refs


@given("git loses the last line of what it is given to keep in the clone")
def git_loses_line(workspace, environment):
    """Puts a git before the others on the PATH that keeps the content it reads from stdin without its last line.

    It stands for a store that is damaged. The scenario fails when aoni gives git the content another way, as the
    archive is then whole and made. The step has to follow aoni there.
    """
    programs = workspace.parent / "losing-git"
    programs.mkdir()
    program = programs / "git"
    real = shutil.which("git")
    program.write_text(
        f"""#!/bin/sh
case " $* " in
*" hash-object "*" --stdin "*) sed '$d' | exec '{real}' "$@" ;;
*) exec '{real}' "$@" ;;
esac
"""
    )
    program.chmod(0o755)
    environment["PATH"] = f"{programs}{os.pathsep}{environment['PATH']}"


@then('once git keeps whole what it is given, "aoni telemetry archive" passes')
def archived_with_whole_git(aoni_binary, workspace, environment):
    (workspace.parent / "losing-git" / "git").unlink()
    archived(aoni_binary, workspace, environment)


@when('the other clone runs "aoni telemetry archive"', target_fixture="result")
def other_clone_archives(aoni_binary, workspace, environment):
    return archive(aoni_binary, other_clone(workspace), environment)


def line(name, month, second, **more):
    record = {"id": name, "type": "state-entry", **more}
    return json.dumps({"at": f"{month}-05T01:02:{second:02d}.004Z", "seq": second + 1, "record": record}) + "\n"


@given(
    parsers.re(
        r'(?P<clones>\d+) clones have each shared on the remote "(?P<remote>[^"]+)" (?P<count>\d+) records '
        r'in each of the months (?P<months>.+)'
    ),
    converters={"clones": int, "count": int},
)
def records_shared_in_months(workspace, environment, clones, remote, count, months):
    """Gives each record a file of its own, as records sent one after another have."""
    for month in re.findall(r'"([^"]+)"', months):
        for clone in range(clones):
            contents = [line(f"{month}-{clone}-{number}", month, number) for number in range(count)]
            share_as_next_clone(workspace, environment, remote, contents, month)


@given(
    parsers.parse(
        '{clones:d} clones have each shared on the remote "{remote}" {size:d} MB of records in one file in the month "{month}"'
    )
)
def large_files_shared(workspace, environment, clones, remote, size, month):
    """Gives each record a field of 100 kB, which stands for many records."""
    for clone in range(clones):
        content = "".join(line(f"{clone}-{number}", month, 0, filler="x" * 100_000) for number in range(size * 10))
        share_as_next_clone(workspace, environment, remote, [content], month)


def lines_by_month(repository, environment, held):
    """Gives the lines of every file in the trees of the commits, as they are, by the month of the ref.

    One git reads all the objects, as a month may have more than a thousand refs.
    """
    with subprocess.Popen(
        ["git", "cat-file", "--batch"], cwd=repository, env=environment, stdin=subprocess.PIPE, stdout=subprocess.PIPE
    ) as reader:

        def read(name):
            reader.stdin.write(f"{name}\n".encode())
            reader.stdin.flush()
            _, kind, size = reader.stdout.readline().decode().split()
            return kind, reader.stdout.read(int(size) + 1)[:-1]

        def files(tree):
            """Gives the content of each file, of a tree whose entries are "<mode> <name>", a zero byte and 20 bytes."""
            while tree:
                entry, _, rest = tree.partition(b"\0")
                kind, content = read(rest[:20].hex())
                yield from files(content) if kind == "tree" else [content.decode()]
                tree = rest[20:]

        lines = {}
        for ref, tip in held.items():
            if read(tip)[0] == "commit":
                contents = files(read(f"{tip}^{{tree}}")[1])
                month = ref.removeprefix(SHARED).split("/")[0]
                lines.setdefault(month, []).extend(
                    line for content in contents for line in content.removesuffix("\n").split("\n")
                )
        reader.stdin.close()
    return lines


@given("the lines of the telemetry on the remotes have been noted", target_fixture="noted_lines")
def lines_noted(workspace, environment):
    """Gives the different lines each remote holds, by the month of their refs."""
    noted = {}
    for repository in workspace.parent.glob("*.git"):
        lines = lines_by_month(repository, environment, refs(repository, environment))
        noted[repository] = {month: set(held) for month, held in lines.items()}
    assert any(noted.values())
    return noted


@then(parsers.parse('the remote "{remote}" holds every line noted, once, in the month it was in'))
def every_line_held_once(workspace, environment, remote, noted_lines):
    repository = bare(workspace, remote)
    lines = lines_by_month(repository, environment, refs(repository, environment))
    assert noted_lines[repository]
    assert {month: sorted(held) for month, held in lines.items()} == {
        month: sorted(noted) for month, noted in noted_lines[repository].items()
    }


def of_month(held, month):
    return {ref: tip for ref, tip in held.items() if ref.startswith(f"{SHARED}{month}/")}


def one_archive(held, month):
    """Gives the ref of the archive of the month, when there is one."""
    (archive_ref,) = [ref for ref in of_month(held, month) if ref.startswith(f"{SHARED}{month}/archive-")]
    return archive_ref


@given(parsers.parse('the month "{month}" is on the remote "{remote}" in an archive alone'))
@then(parsers.parse('the month "{month}" is on the remote "{remote}" in an archive alone'))
def month_in_archive_alone(workspace, environment, month, remote):
    held = refs(bare(workspace, remote), environment)
    assert list(of_month(held, month)) == [one_archive(held, month)], held


@then(parsers.parse('the month "{month}" is on the remote "{remote}" in an archive and the ref "{ref}"'))
def month_in_archive_and_ref(workspace, environment, month, remote, ref):
    """The ref may have the name of an archive, and points at the file it was pointed at."""
    repository = bare(workspace, remote)
    held = refs(repository, environment)
    assert git(repository, environment, "cat-file", "blob", held.pop(ref)) == "no commit\n"
    assert list(of_month(held, month)) == [one_archive(held, month)], held


@then(parsers.parse('the month "{month}" is on the remote "{remote}" in {count:d} refs'))
def month_in_refs(workspace, environment, month, remote, count):
    held = of_month(refs(bare(workspace, remote), environment), month)
    assert len(held) == count, held


@given(parsers.parse('the clone holds the month "{month}" in an archive alone'))
@then(parsers.parse('the clone holds the month "{month}" in an archive alone'))
def clone_holds_archive_alone(workspace, environment, month):
    listed = git(workspace, environment, "for-each-ref", "--format=%(refname) %(objectname)", SHARED)
    held = dict(entry.split() for entry in listed.splitlines())
    assert list(of_month(held, month)) == [one_archive(held, month)], held


@given("the clone holds the running month in an archive alone")
def clone_holds_running_archive_alone(workspace, environment):
    clone_holds_archive_alone(workspace, environment, running_month())


@then(
    parsers.parse(
        'the month "{month}" is on the remote "{remote}" in a new archive alone, after those noted, '
        "with {kept:d} of their files and {more:d} more"
    )
)
def month_in_new_archive(workspace, environment, month, remote, kept, more, noted_refs):
    """Reads the files by their objects, so that one that was written again with the same lines is the same file."""
    repository = bare(workspace, remote)
    held = refs(repository, environment)
    ref = one_archive(held, month)
    assert list(of_month(held, month)) == [ref] and ref not in noted_refs, held
    parents = git(repository, environment, "rev-parse", f"{ref}^@").split()
    assert sorted(parents) == sorted(of_month(noted_refs, month).values())
    before = {file for tip in parents for file in files_of(repository, environment, tip)}
    after = files_of(repository, environment, ref)
    assert len(set(after)) == len(after)
    assert (len(set(after) & before), len(set(after) - before)) == (kept, more), after


def files_of(repository, environment, tip):
    return [entry.split()[2] for entry in git(repository, environment, "ls-tree", "-r", tip).splitlines()]


@then("the clone holds the refs of the telemetry noted")
def clone_holds_noted(workspace, environment, noted_refs):
    listed = git(workspace, environment, "for-each-ref", "--format=%(refname) %(objectname)", SHARED)
    held = dict(entry.split() for entry in listed.splitlines())
    assert {ref: held.get(ref) for ref in noted_refs} == noted_refs


@then("the clone holds no ref of the telemetry noted")
def clone_holds_none_noted(workspace, environment, noted_refs):
    held = git(workspace, environment, "for-each-ref", "--format=%(refname)", SHARED).split()
    assert noted_refs
    assert not noted_refs.keys() & set(held), held


@then(
    parsers.parse(
        'the refs noted of the running month and of "{first}" and "{second}" are all the others on the remote "{remote}", '
        "as they were"
    )
)
def other_refs_as_noted(workspace, environment, first, second, remote, noted_refs):
    kept = {ref: tip for month in (running_month(), first, second) for ref, tip in of_month(noted_refs, month).items()}
    assert len(kept) == 3, noted_refs
    held = refs(bare(workspace, remote), environment)
    assert {ref: tip for ref, tip in held.items() if "/archive-" not in ref} == kept


@given(parsers.parse('{count:d} clones of the remote "{remote}" have run "aoni telemetry archive" at the same time'))
def archived_at_once(aoni_binary, workspace, environment, count, remote):
    clones = [workspace.parent / f"clone-{number}" for number in range(count)]
    for clone in clones:
        git(workspace.parent, environment, "clone", "-q", bare(workspace, remote).as_uri(), str(clone))
    started = [
        subprocess.Popen(
            [str(aoni_binary), "telemetry", "archive"],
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
    assert [(stdout, code) for stdout, _, code in ended] == [("", 0)] * count, ended


MOMENT = r"(?P<moment>just before the first push of the agent reaches it|while the first push of the agent is under way)"


def changed(workspace):
    return workspace.parent / "changed"


def change_once(workspace, environment, remote, moment, command):
    """Runs the command of the shell once, at the moment of the first push of the workspace to the remote.

    git starts the program of remote.<name>.receivepack to reach the remote, before it reads the refs there, and the
    hook pre-push once it has read them.
    """
    once = f"[ -e '{changed(workspace)}' ] || {{ touch '{changed(workspace)}'; (unset $(git rev-parse --local-env-vars); {command}) >&2; }}\n"
    if moment.startswith("while"):
        script = workspace / ".git" / "hooks" / "pre-push"
        script.parent.mkdir(exist_ok=True)
        script.write_text(f"#!/bin/sh\n{once}")
    else:
        script = workspace.parent / "receive-pack"
        script.write_text(f'#!/bin/sh\n{once}exec git-receive-pack "$@"\n')
        git(workspace, environment, "config", f"remote.{remote}.receivepack", str(script))
    script.chmod(0o755)


@given(parsers.re(rf'the clone that shared last adds a record to its ref on the remote "(?P<remote>[^"]+)" {MOMENT}'))
def record_added_meanwhile(workspace, environment, remote, moment, noted_lines):
    """Writes the commit now and moves the ref to it at the moment, and counts the line among those noted."""
    repository = bare(workspace, remote)
    ref, tip = [(ref, tip) for ref, tip in refs(repository, environment).items() if "/clone-" in ref][-1]
    month, name = ref.removeprefix(SHARED).split("/")
    added = line("added-meanwhile", month, 9)
    (before,) = lines_by_month(repository, environment, {ref: tip}).values()
    share_by_hand(workspace, environment, remote, name, ["\n".join(before) + "\n" + added], month)
    later = refs(repository, environment)[ref]
    git(repository, environment, "update-ref", ref, tip)
    noted_lines[repository][month].add(added.removesuffix("\n"))
    change_once(workspace, environment, remote, moment, f"git -C '{repository}' update-ref {ref} {later}")


@given(parsers.re(rf'the other clone runs "aoni telemetry archive" on the remote "(?P<remote>[^"]+)" {MOMENT}'))
def archived_meanwhile(aoni_binary, workspace, environment, remote, moment):
    change_once(
        workspace, environment, remote, moment, f"cd '{other_clone(workspace)}' && '{aoni_binary}' telemetry archive"
    )


@given(
    parsers.re(rf'somebody adds a record to the archive of "(?P<month>[^"]+)" on the remote "(?P<remote>[^"]+)" {MOMENT}')
)
def archive_added_to_meanwhile(workspace, environment, month, remote, moment, noted_lines):
    """Writes the commit now and moves the ref to it at the moment, and counts the line among those noted."""
    repository = bare(workspace, remote)
    held = refs(repository, environment)
    ref = one_archive(held, month)
    record_added_to_archive(workspace, environment, month, remote)
    later = refs(repository, environment)[ref]
    git(repository, environment, "update-ref", ref, held[ref])
    noted_lines[repository][month].add(by_hand(month).removesuffix("\n"))
    change_once(workspace, environment, remote, moment, f"git -C '{repository}' update-ref {ref} {later}")


@then("the change to the remote was made")
def change_was_made(workspace):
    assert changed(workspace).exists()


def kept_refs(workspace):
    return workspace.parent / "kept-refs"


@given(parsers.parse('the remote "{remote}" keeps what its refs are after each change to one'))
def refs_kept_after_each_change(workspace, remote):
    """git runs the hook once for each change it makes as one, whether that is of one ref or of several."""
    hook = bare(workspace, remote) / "hooks" / "reference-transaction"
    hook.parent.mkdir(exist_ok=True)
    listing = "git for-each-ref --format='%(refname) %(objectname)' " + SHARED
    hook.write_text(f"#!/bin/sh\n[ \"$1\" = committed ] || exit 0\n{{ echo change; {listing}; }} >> '{kept_refs(workspace)}'\n")
    hook.chmod(0o755)


@then(parsers.parse('the remote "{remote}" held every line noted after each change to a ref'))
def every_line_held_at_any_time(workspace, environment, remote, noted_lines):
    repository = bare(workspace, remote)
    changes = kept_refs(workspace).read_text().split("change\n")[1:]
    assert changes
    for change in changes:
        lines = lines_by_month(repository, environment, dict(entry.split() for entry in change.splitlines()))
        assert {month: set(held) for month, held in lines.items()} == noted_lines[repository], change


@given(parsers.parse('the remote "{remote}" can be reached again'))
def remote_reachable(workspace, remote):
    away(workspace, remote).rename(bare(workspace, remote))


def away(workspace, remote):
    """Gives where the step of a remote that cannot be reached puts its repository."""
    return workspace.parent / f"{remote}-away"


@given(parsers.parse('the remote "{remote}" refuses to delete a ref'))
def remote_refuses_deletion(workspace, remote):
    """git gives the hook the name of the ref, its object and the new one, which is all zeros for a ref to delete."""
    refuse(bare(workspace, remote) / "hooks" / "update", 'case "$3" in *[!0]*) exit 0 ;; esac\n')


@given(parsers.parse('the remote "{remote}" refuses every change to the refs of the month "{month}"'))
def remote_refuses_month(workspace, remote, month):
    refuse(bare(workspace, remote) / "hooks" / "update", f'case "$1" in {SHARED}{month}/*) ;; *) exit 0 ;; esac\n')


@given(parsers.parse('the remote "{remote}" takes no push of several refs as one'))
def remote_not_atomic(workspace, environment, remote):
    git(bare(workspace, remote), environment, "config", "receive.advertiseAtomic", "false")


@then(parsers.parse('the telemetry on the remote "{remote}" is what was noted, once nothing is in the way'))
def telemetry_is_noted_once_free(workspace, environment, remote, noted_refs):
    repository = bare(workspace, remote)
    if away(workspace, remote).exists():
        remote_reachable(workspace, remote)
    for hook in ("pre-receive", "update"):
        (repository / "hooks" / hook).unlink(missing_ok=True)
    (workspace / ".git" / "hooks" / "pre-push").unlink(missing_ok=True)
    git(repository, environment, "config", "receive.advertiseAtomic", "true")
    assert refs(repository, environment) == noted_refs


def told_by_push(workspace):
    return workspace.parent / "told-by-push"


def told(workspace):
    return workspace.parent / "told"


@given("the clone has a hook that keeps what aoni has told by the time of a push")
def hook_keeps_stderr(workspace):
    hook = workspace / ".git" / "hooks" / "pre-push"
    hook.parent.mkdir(exist_ok=True)
    hook.write_text(f"#!/bin/sh\ncp '{told(workspace)}' '{told_by_push(workspace)}'\n")
    hook.chmod(0o755)


@when(parsers.parse('the agent runs "aoni {arguments}" with a file as its stderr'), target_fixture="result")
def run_with_file_as_stderr(aoni_binary, workspace, environment, arguments):
    with told(workspace).open("w") as stderr:
        return subprocess.run(
            [str(aoni_binary), *arguments.split()],
            cwd=workspace,
            env=environment,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=stderr,
            text=True,
        )


@then(parsers.parse('stderr held "{text}" by the time of the push'))
def stderr_held_by_push(workspace, text):
    held = told_by_push(workspace).read_text()
    assert text in held, held


@then(parsers.parse('no file of the telemetry on the remote "{remote}" is larger than 1 MB'))
def no_large_file(workspace, environment, remote):
    repository = bare(workspace, remote)
    entries = [
        entry
        for tip in refs(repository, environment).values()
        for entry in git(repository, environment, "ls-tree", "-r", "-l", tip).splitlines()
    ]
    assert entries
    assert [entry for entry in entries if int(entry.split()[3]) > ONE_MB] == []


@given(parsers.parse('what this clone has shared on the remote "{remote}" was shared in the month "{month}"'))
def shared_in_month(workspace, environment, remote, month):
    """Moves the refs of this clone to the month, there and here, as a scenario cannot wait for the next one.

    A month the store of the telemetry keeps is known by its value, alone or in the name of a ref, not by the names
    of the tables and their columns.
    """
    sent = running_month()
    names = [ref.rpartition("/")[2] for ref in refs(bare(workspace, remote), environment)]
    assert names
    for repository in (bare(workspace, remote), workspace):
        for name in names:
            tip = git(repository, environment, "rev-parse", f"{SHARED}{sent}/{name}").strip()
            git(repository, environment, "update-ref", f"{SHARED}{month}/{name}", tip)
            git(repository, environment, "update-ref", "-d", f"{SHARED}{sent}/{name}")
    database, _ = telemetry_files(workspace, environment)
    store = sqlite3.connect(database)
    with store:
        for (table,) in store.execute("SELECT name FROM sqlite_master WHERE type = 'table'").fetchall():
            for column in [described[1] for described in store.execute(f'PRAGMA table_info("{table}")')]:
                for old, new in [(sent, month)] + [(f"{sent}/{name}", f"{month}/{name}") for name in names]:
                    store.execute(
                        f'UPDATE "{table}" SET "{column}" = replace("{column}", ?, ?) '
                        f'WHERE typeof("{column}") = \'text\' AND ("{column}" = ? OR instr("{column}", ?) > 0 AND instr(?, \'/\') > 0)',
                        (old, new, old, old, old),
                    )
    store.close()


@given(parsers.parse('somebody whose clock is ahead has archived the running month on the remote "{remote}"'))
def running_month_archived(workspace, environment, remote):
    repository = bare(workspace, remote)
    month = running_month()
    held = refs(repository, environment)
    ((_, lines),) = lines_by_month(repository, environment, held).items()
    put_archive_in_place(workspace, environment, remote, month, "\n".join(lines) + "\n")


@given(
    parsers.parse(
        'somebody has put an archive in the place of the refs of the month "{month}" on the remote "{remote}" with the lines'
    )
)
def archive_in_place(workspace, environment, month, remote, docstring):
    put_archive_in_place(workspace, environment, remote, month, f"{docstring}\n")


def put_archive_in_place(workspace, environment, remote, month, content):
    repository = bare(workspace, remote)
    replaced = of_month(refs(repository, environment), month)
    assert replaced
    share_by_hand(workspace, environment, remote, "archive-by-hand", [content], month)
    for ref in replaced:
        git(repository, environment, "update-ref", "-d", ref)


@given(
    parsers.parse('somebody has written the archive of the month "{month}" anew with no record on the remote "{remote}"')
)
def archive_written_anew(workspace, environment, month, remote):
    write_anew(workspace, environment, remote, one_archive(refs(bare(workspace, remote), environment), month))


@given(
    parsers.parse(
        'somebody has taken the files out of the archive of the month "{month}" by a commit on the remote "{remote}"'
    )
)
def files_taken_out(workspace, environment, month, remote):
    commit_on_archive(workspace, environment, month, remote, "")


def by_hand(month):
    return line("written-by-hand", month, 0)


@given(
    parsers.parse('somebody has added a record to the archive of the month "{month}" by a commit on the remote "{remote}"')
)
def record_added_to_archive(workspace, environment, month, remote):
    """Puts the record in a file more, of a day no archive has a file of."""
    repository = bare(workspace, remote)
    held = refs(repository, environment)
    blob = git(repository, environment, "hash-object", "-w", "--stdin", given=by_hand(month)).strip()
    entries = git(repository, environment, "ls-tree", "-r", held[one_archive(held, month)])
    commit_on_archive(workspace, environment, month, remote, f"{entries}100644 {blob}\t00/0001.jsonl\n")


@given(
    parsers.parse(
        'somebody has written another record into the files of the archive of the month "{month}" by a commit '
        'on the remote "{remote}"'
    )
)
def files_written_anew(workspace, environment, month, remote):
    """Gives each file of the archive the content of one other record, under the name it had."""
    repository = bare(workspace, remote)
    held = refs(repository, environment)
    blob = git(repository, environment, "hash-object", "-w", "--stdin", given=by_hand(month)).strip()
    entries = git(repository, environment, "ls-tree", "-r", held[one_archive(held, month)]).splitlines()
    commit_on_archive(
        workspace, environment, month, remote, "".join(f"100644 {blob}\t{entry.split(chr(9))[1]}\n" for entry in entries)
    )


def commit_on_archive(workspace, environment, month, remote, entries):
    """Adds a commit to the archive whose tree holds the entries alone, each as git update-index reads it."""
    repository = bare(workspace, remote)
    held = refs(repository, environment)
    ref = one_archive(held, month)
    index = {**environment, "GIT_INDEX_FILE": str(workspace.parent / "by-hand.index")}
    git(repository, index, "update-index", "--add", "--index-info", given=entries)
    tree = git(repository, index, "write-tree").strip()
    made = git(repository, environment, "commit-tree", "-m", "x", "-p", held[ref], tree).strip()
    git(repository, environment, "update-ref", ref, made)


@given(parsers.parse('somebody has pointed the archive of the month "{month}" at a file on the remote "{remote}"'))
def archive_pointed_at_file(workspace, environment, month, remote):
    ref_pointed_at_file(workspace, environment, one_archive(refs(bare(workspace, remote), environment), month), remote)


@given("the refs of telemetry have been deleted from the clone")
def refs_deleted_from_clone(workspace, environment):
    held = git(workspace, environment, "for-each-ref", "--format=%(refname)", SHARED).split()
    assert held
    for ref in held:
        git(workspace, environment, "update-ref", "-d", ref)


@then('"aoni telemetry" prints what was noted')
def telemetry_prints_noted(aoni_binary, workspace, environment, noted):
    assert printed(aoni_binary, workspace, environment).stdout == noted
