#!/bin/bash
set -u

base=$(git merge-base HEAD origin/master 2>/dev/null || git merge-base HEAD master) || exit 2
short=$(git rev-parse --short "$base") || exit 2

count() {
	local tracked untracked lines file n
	tracked=$(git diff --numstat "$base" -- '*.go' ':!tools/**' "$@") || return 2
	untracked=$(git ls-files --others --exclude-standard -- '*.go' ':!tools/**' "$@") || return 2
	lines=$(printf '%s\n' "$tracked" | awk '$1 != "-" {n += $1 + $2} END {print n + 0}') || return 2
	for file in $untracked; do
		n=$(wc -l < "$file") || return 2
		lines=$((lines + n))
	done
	echo "$lines"
}

production_limit=300
all_limit=500
production=$(count ':!*_test.go') || exit 2
all=$(count) || exit 2
echo "change-size: $production production lines, $all Go lines with tests, changed since $short"
status=0
if [ "$production" -gt "$production_limit" ]; then
	echo "FAIL change-size: $production production lines, over $production_limit: split the task (.shampoo/tasks.md)"
	status=1
fi
if [ "$all" -gt "$all_limit" ]; then
	echo "FAIL change-size: $all Go lines with tests, over $all_limit: split the task (.shampoo/tasks.md)"
	status=1
fi
exit $status
