"""A fake review screen that speaks the CLI of difit, as aoni calls it.

Run as `fake_screen.py <state> <arguments of difit>...`. <state> is a directory that holds screen.json, what
the screen holds, and calls.json, the arguments of every call, oldest first. It answers:

- `<target> <compare-with> --background [--comment <json>]...`: starts a screen on a new port holding the
  threads of the comments, and prints {"port", "url", "pid"}. It fails while screen.json has a "failure".
  The "pid" is the next of screen.json's "pids", processes the tests hold for the servers of the screens, so a
  test sees which screen was signalled; a "printed_pid" in screen.json, a JSON value, is printed in its place. The
  screen started before it is kept in "earlier", still running.
- `comment get --port <port> --format json`: prints {"version", "threads"} while the screen on that port runs.
- `comment add --port <port> <json>`: adds the comments to the screen on that port. It fails while screen.json
  has a "refusal".

A comment is a thread or a reply as difit imports them: a reply goes to the thread at the same file and
position that was updated last, the first of them on a tie. A comment without "createdAt" is created at the
time of the call, the same for every comment of the call, as difit takes them within one millisecond. Any other
call fails.
"""

import json
import sys
from datetime import datetime, timezone
from pathlib import Path

state = Path(sys.argv[1])
arguments = sys.argv[2:]
calls = json.loads((state / "calls.json").read_text())
(state / "calls.json").write_text(json.dumps([*calls, arguments]))
screen = json.loads((state / "screen.json").read_text())
now = datetime.now(timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")


def lines(position):
    line = position["line"]
    return (line, line) if isinstance(line, int) else (line["start"], line["end"])


def place(comment):
    return comment["filePath"], comment["position"]["side"], lines(comment["position"])


def message(comment, created, updated):
    screen["messages"] += 1
    author = {"author": comment["author"]} if "author" in comment else {}
    return {"id": f"m{screen['messages']}", "body": comment["body"], **author, "createdAt": created, "updatedAt": updated}


def moment(time):
    return datetime.fromisoformat(time.replace("Z", "+00:00"))


def take(held, comments):
    for comment in comments if isinstance(comments, list) else [comments]:
        created = comment.get("createdAt", now)
        updated = comment.get("updatedAt", created)
        if comment["type"] == "thread":
            screen["ids"] += 1
            thread = {
                "id": f"t{screen['ids']}",
                "filePath": comment["filePath"],
                "position": comment["position"],
                "messages": [message(comment, created, updated)],
                "createdAt": created,
                "updatedAt": updated,
            }
            held["threads"].append(thread)
        else:
            at_place = [t for t in held["threads"] if place(t) == place(comment)]
            (thread,) = sorted(at_place, key=lambda t: moment(t["updatedAt"]), reverse=True)[:1]
            thread["messages"].append(message(comment, created, updated))
            thread["updatedAt"] = max(thread["updatedAt"], updated, key=moment)
    held["version"] += 1


def running(port):
    """The screen that runs on the port: the one started last, or one started before it."""
    for held in [screen, *screen["earlier"]]:
        if held["running"] and int(port) == held["port"]:
            return held
    sys.exit(f"Error: Cannot connect to difit server on port {port}. Is the server running?")


if arguments[:2] == ["comment", "get"] and len(arguments) == 6 and set(arguments[2::2]) == {"--port", "--format"}:
    options = dict(zip(arguments[2::2], arguments[3::2]))
    if options["--format"] != "json":
        sys.exit(f"unexpected format: {options['--format']}")
    held = running(options["--port"])
    print(json.dumps({"version": held["version"], "threads": held["threads"]}))
elif arguments[:3] == ["comment", "add", "--port"] and len(arguments) == 5:
    held = running(arguments[3])
    if screen["refusal"]:
        sys.exit(screen["refusal"])
    take(held, json.loads(arguments[4]))
elif len(arguments) >= 3 and arguments[2] == "--background" and set(arguments[3::2]) <= {"--comment"} and len(arguments) % 2:
    if screen["failure"]:
        sys.exit(screen["failure"])
    if not screen["pids"]:
        sys.exit("no process of the tests is left to stand for the server of a screen")
    if screen["pid"] is not None:
        kept = ("running", "port", "threads", "version", "pid")
        screen["earlier"] = [{key: screen[key] for key in kept}, *screen["earlier"]]
    pid, *screen["pids"] = screen["pids"]
    screen.update(running=True, port=screen["port"] + 1, threads=[], version=0, pid=pid)
    for comment in arguments[4::2]:
        take(screen, json.loads(comment))
    printed = json.loads(screen["printed_pid"]) if screen["printed_pid"] else screen["pid"]
    print(json.dumps({"port": screen["port"], "url": f"http://localhost:{screen['port']}", "pid": printed}))
else:
    sys.exit(f"unexpected difit call: {arguments}")
(state / "screen.json").write_text(json.dumps(screen))
