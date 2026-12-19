"""Replays a history that a Given builds through aoni from a copy, once a scenario of the run has built the same one.

A history is what the steps of a scenario have done up to a Given wrapped in `replayed`, named by each step's
function and text. The first scenario of the run to reach a history builds it through aoni, and keeps a copy of
its temporary directory, which holds the workspace with its .git, aoni's ledger and records, the fake gh and the
transcripts, with the fixtures the steps filled. Any later scenario that reaches the same history, in any
pytest-xdist worker, takes that copy in place of building it again, so aoni still made every byte of it. The steps
of a history therefore keep their effects in the temporary directory and in those fixtures.
"""

import fcntl
import functools
import hashlib
import inspect
import json
import shutil

import pytest

STEPS = pytest.StashKey[list]()


def pytest_bdd_before_step(request, step, step_func):
    request.node.stash.setdefault(STEPS, []).append(
        [
            step_func.__module__,
            step_func.__qualname__,
            step.type,
            step.name,
            step.docstring,
            None if step.datatable is None else step.datatable.raw(),
        ]
    )


@pytest.fixture(scope="session")
def histories(pytestconfig, tmp_path_factory):
    """Gives the directory of the histories of this run, which every pytest-xdist worker of the run shares."""
    temporary = tmp_path_factory.getbasetemp()
    directory = (temporary.parent if hasattr(pytestconfig, "workerinput") else temporary) / "histories"
    directory.mkdir(exist_ok=True)
    return directory


def replayed(*kept):
    """Makes a Given take the history from a copy when one was kept, and keep a copy of the history it builds.

    kept names the fixtures, lists or dicts, that the steps of the history fill beside the temporary directory.
    """

    def replay(step):
        parameters = inspect.signature(step).parameters
        added = [name for name in ["request", "tmp_path", "histories", *kept] if name not in parameters]

        @functools.wraps(step)
        def given(**arguments):
            tmp_path = arguments["tmp_path"]
            key = json.dumps(arguments["request"].node.stash[STEPS])
            history = arguments["histories"] / hashlib.sha256(key.encode()).hexdigest()
            with history.with_suffix(".lock").open("w") as lock:
                fcntl.flock(lock, fcntl.LOCK_EX)
                record = history / "fixtures.json"
                if record.exists():
                    restore(history / "tree", json.loads(record.read_text()), tmp_path, arguments)
                    return
                step(**{name: arguments[name] for name in parameters})
                partial = history / "partial"
                shutil.rmtree(partial, ignore_errors=True)
                shutil.copytree(tmp_path, partial, symlinks=True)
                shutil.rmtree(history / "tree", ignore_errors=True)
                partial.replace(history / "tree")
                record.write_text(json.dumps({"root": str(tmp_path), "fixtures": {name: arguments[name] for name in kept}}))

        given.__signature__ = inspect.Signature(
            [*parameters.values(), *(inspect.Parameter(name, inspect.Parameter.POSITIONAL_OR_KEYWORD) for name in added)]
        )
        return given

    return replay


def restore(tree, record, tmp_path, fixtures):
    """Puts the copy of tree in tmp_path in place of what is there, with the paths in it under tmp_path, and fills the fixtures."""
    for entry in tmp_path.iterdir():
        if entry.is_dir() and not entry.is_symlink():
            shutil.rmtree(entry)
        else:
            entry.unlink()
    shutil.copytree(tree, tmp_path, symlinks=True, dirs_exist_ok=True)
    root, moved = f"{record['root']}/".encode(), f"{tmp_path}/".encode()
    for path in tmp_path.rglob("*"):
        if path.is_file() and not path.is_symlink():
            content = path.read_bytes()
            if root in content:
                path.write_bytes(content.replace(root, moved))
    for name, value in record["fixtures"].items():
        match fixtures[name]:
            case dict() as filled:
                filled.clear()
                filled.update(value)
            case list() as filled:
                filled[:] = value
            case other:
                raise TypeError(f"the kept fixture {name} is a {type(other).__name__}, not a list or a dict")
