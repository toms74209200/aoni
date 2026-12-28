#!/bin/bash
set -u

root=$(git rev-parse --show-toplevel) || exit 2
check="$root/scripts/check-commit.sh"
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.invalid GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.invalid
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
cd "$work" || exit 2
git init -q -b master || exit 2
failures=0
expect() {
	expected=$1
	shift
	"$check" "$@" >"$work/out" 2>&1
	actual=$?
	[ "$actual" -eq "$expected" ] || { echo "FAIL check-commit.sh $1 \"$message\": exit $actual, expected $expected"; cat "$work/out"; failures=$((failures + 1)); }
}
judge() {
	message=$3
	printf '%s\n' "$message" >"$work/message" || exit 2
	git commit -q --allow-empty -F "$work/message" || exit 2
	expect "$1" --msg-file "$work/message"
	expect "$2" --rev HEAD
}
judge 0 0 ":bug: Fix the greeting"
judge 0 1 "fixup! :bug: Fix the greeting"
judge 1 1 "fixup! the greeting"
judge 1 1 "fixup! :bug: Fix the greeting, the farewell"
judge 1 1 ":bug: fixup! Fix the greeting"
judge 1 1 "squash! :bug: Fix the greeting"
[ $failures -eq 0 ] && echo "check-commit: all cases pass"
[ $failures -eq 0 ]
