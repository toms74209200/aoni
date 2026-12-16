"""A fake review screen that speaks the CLI of difit, as aoni calls it.

Run as `fake_screen.py <state> <arguments of difit>...`. <state> is a directory that holds screen.json, what
the screen holds, and calls.json, the arguments of every call, oldest first. It answers:

- `<target> <compare-with> --background [--comment <json>]...`: starts a screen on a new port holding the
  threads of the comments, and prints {"port", "url", "pid"}. It fails while screen.json has a "failure".
- `comment get --port <port> --format json`: prints {"version", "threads"} while the screen on that port runs.
- `comment add --port <port> <json>`: adds the comments to the screen on that port. It fails while screen.json
  has a "refusal".

A comment is a thread or a reply as difit imports them: a reply goes to the latest thread at the same file
and position. Any other call fails.
"""

import json
import os
import sys
from pathlib import Path

state = Path(sys.argv[1])
arguments = sys.argv[2:]
calls = json.loads((state / "calls.json").read_text())
(state / "calls.json").write_text(json.dumps([*calls, arguments]))
screen = json.loads((state / "screen.json").read_text())


def lines(position):
    line = position["line"]
    return (line, line) if isinstance(line, int) else (line["start"], line["end"])


def place(comment):
    return comment["filePath"], comment["position"]["side"], lines(comment["position"])


def message(comment):
    screen["messages"] += 1
    author = {"author": comment["author"]} if "author" in comment else {}
    return {"id": f"m{screen['messages']}", "body": comment["body"], **author, "createdAt": "", "updatedAt": ""}


def take(comments):
    for comment in comments if isinstance(comments, list) else [comments]:
        if comment["type"] == "thread":
            screen["ids"] += 1
            thread = {
                "id": f"t{screen['ids']}",
                "filePath": comment["filePath"],
                "position": comment["position"],
                "messages": [message(comment)],
                "createdAt": "",
                "updatedAt": "",
            }
            screen["threads"].append(thread)
        else:
            (thread,) = [t for t in screen["threads"] if place(t) == place(comment)][-1:]
            thread["messages"].append(message(comment))
    screen["version"] += 1


def running(port):
    if not screen["running"] or int(port) != screen["port"]:
        sys.exit(f"Error: Cannot connect to difit server on port {port}. Is the server running?")


if arguments[:2] == ["comment", "get"] and len(arguments) == 6 and set(arguments[2::2]) == {"--port", "--format"}:
    options = dict(zip(arguments[2::2], arguments[3::2]))
    if options["--format"] != "json":
        sys.exit(f"unexpected format: {options['--format']}")
    running(options["--port"])
    print(json.dumps({"version": screen["version"], "threads": screen["threads"]}))
elif arguments[:3] == ["comment", "add", "--port"] and len(arguments) == 5:
    running(arguments[3])
    if screen["refusal"]:
        sys.exit(screen["refusal"])
    take(json.loads(arguments[4]))
elif len(arguments) >= 3 and arguments[2] == "--background" and set(arguments[3::2]) <= {"--comment"} and len(arguments) % 2:
    if screen["failure"]:
        sys.exit(screen["failure"])
    screen.update(running=True, port=screen["port"] + 1, threads=[], version=0)
    for comment in arguments[4::2]:
        take(json.loads(comment))
    print(json.dumps({"port": screen["port"], "url": f"http://localhost:{screen['port']}", "pid": os.getpid()}))
else:
    sys.exit(f"unexpected difit call: {arguments}")
(state / "screen.json").write_text(json.dumps(screen))
