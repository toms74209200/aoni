#!/bin/sh
set -u

root=$(cd "$(dirname "$0")/.." && pwd) || exit 2
mkdir -p "$root/out" || exit 2
work=$(mktemp -d "$root/out/gitflags.XXXXXX") || exit 2
trap 'rm -rf "$work"' EXIT
cat >"$work/input" || exit 2

if go build -C "$root/tools" -o "$work/gitflags" ./gitflags 2>"$work/build.log"; then
	(ulimit -c 0 && GOTRACEBACK=crash "$work/gitflags" <"$work/input" 2>"$work/check.log")
	status=$?
	case $status in
	0 | 2)
		mv "$work/gitflags" "$root/out/gitflags" || exit 2
		cat "$work/check.log" >&2
		exit $status
		;;
	esac
	cat "$work/check.log" >&2
	echo "deny-git-flags: the check built from the working tree crashed; using the last good build" >&2
else
	cat "$work/build.log" >&2
	echo "deny-git-flags: cannot build the check from the working tree; using the last good build" >&2
fi
[ -x "$root/out/gitflags" ] || { echo "deny-git-flags: no good build of the check exists" >&2; exit 2; }
"$root/out/gitflags" <"$work/input" || exit 2
