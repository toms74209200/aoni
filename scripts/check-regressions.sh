#!/bin/sh
set -u

[ $# -eq 0 ] || { echo "usage: check-regressions.sh" >&2; exit 2; }
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
base=$(git merge-base HEAD origin/master 2>/dev/null || git merge-base HEAD master) || exit 2
changed=$(git diff --name-only "$base") || exit 2
untracked=$(git ls-files --others --exclude-standard) || exit 2
if ! printf '%s\n%s\n' "$changed" "$untracked" | sed '/^$/d' | grep -qv '^features/'; then
	enforced=$(scripts/newly-enforced-scenarios.sh "$base") || exit 2
	[ -n "$enforced" ] || { echo "check-regressions: only feature files changed, and no scenario is newly enforced"; exit 0; }
fi
exec scripts/test-acceptance.sh
