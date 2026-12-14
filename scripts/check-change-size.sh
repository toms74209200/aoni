#!/bin/bash
set -u

limit=300
base=$(git merge-base HEAD origin/master 2>/dev/null || git merge-base HEAD master) || exit 2
tracked=$(git diff --numstat "$base" -- '*.go' ':!*_test.go' ':!tools/**') || exit 2
untracked=$(git ls-files --others --exclude-standard -- '*.go' ':!*_test.go' ':!tools/**') || exit 2
lines=$(printf '%s\n' "$tracked" | awk '$1 != "-" {n += $1 + $2} END {print n + 0}') || exit 2
for file in $untracked; do
	count=$(wc -l < "$file") || exit 2
	lines=$((lines + count))
done
short=$(git rev-parse --short "$base") || exit 2
if [ "$lines" -le "$limit" ]; then
	echo "change-size: $lines production lines changed since $short"
	exit 0
fi
echo "FAIL change-size: $lines production lines changed since $short, over $limit: split the task (.shampoo/tasks.md)"
exit 1
