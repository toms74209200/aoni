#!/bin/bash
set -u

case $# in
0)
	base=$(git merge-base HEAD origin/master 2>/dev/null || git merge-base HEAD master) || exit 2
	head=HEAD
	;;
2)
	base=$1
	head=$2
	;;
*)
	echo "usage: check-fixup-commits.sh [<base> <head>]" >&2
	exit 2
	;;
esac
commits=$(git rev-list --no-merges "$base..$head") || exit 2
short=$(git rev-parse --short "$base") || exit 2
failed=0
for commit in $commits; do
	line=$(git log -1 --format='%h %s' "$commit") || exit 2
	case ${line#* } in
	'fixup! '* | 'squash! '* | 'amend! '*)
		echo "FAIL $line: a fixup commit; squash it with git rebase --autosquash before the PR (#119)"
		failed=1
		;;
	esac
done
[ $failed -eq 0 ] || exit 1
echo "fixup-commits: no fixup or squash commit after $short"
