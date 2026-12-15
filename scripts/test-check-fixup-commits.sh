#!/bin/bash
set -u

root=$(git rev-parse --show-toplevel) || exit 2
check="$root/scripts/check-fixup-commits.sh"
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.invalid GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.invalid
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
cd "$work" || exit 2
git init -q -b master || exit 2
git commit -q --allow-empty -m base || exit 2
git commit -q --allow-empty -m "fixup! base" || exit 2
git switch -q -c task master || exit 2
git commit -q --allow-empty -m ordinary || exit 2
git commit -q --allow-empty -m "mention fixup! in the middle" || exit 2
git switch -q master || exit 2
git commit -q --allow-empty -m "squash! base" || exit 2
git switch -q task || exit 2
failures=0
expect() {
	expected=$1
	shift
	"$check" "$@" >"$work/out" 2>&1
	actual=$?
	[ "$actual" -eq "$expected" ] || { echo "FAIL check-fixup-commits.sh $*: exit $actual, expected $expected"; cat "$work/out"; failures=$((failures + 1)); }
}
names() {
	for commit in "$@"; do
		grep -q "^FAIL $commit " "$work/out" || { echo "FAIL check-fixup-commits.sh does not name $commit"; cat "$work/out"; failures=$((failures + 1)); }
	done
	[ "$(grep -c '^FAIL ' "$work/out")" -eq $# ] || { echo "FAIL check-fixup-commits.sh names other commits than $*"; cat "$work/out"; failures=$((failures + 1)); }
}
expect 0 master task
expect 0
git commit -q --allow-empty -m "fixup! ordinary" || exit 2
fixup=$(git rev-parse --short HEAD) || exit 2
git commit -q --allow-empty -m "squash! ordinary" || exit 2
squash=$(git rev-parse --short HEAD) || exit 2
git commit -q --allow-empty -m "amend! ordinary" || exit 2
amend=$(git rev-parse --short HEAD) || exit 2
expect 1 master task
names "$fixup" "$squash" "$amend"
expect 1
names "$fixup" "$squash" "$amend"
git update-ref refs/remotes/origin/master master || exit 2
git branch -q -D master || exit 2
expect 1
names "$fixup" "$squash" "$amend"
git update-ref -d refs/remotes/origin/master || exit 2
expect 2
expect 2 task missing
expect 2 task
[ $failures -eq 0 ] && echo "check-fixup-commits: all cases pass"
[ $failures -eq 0 ]
