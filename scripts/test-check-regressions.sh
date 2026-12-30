#!/bin/bash
set -u

root=$(git rev-parse --show-toplevel) || exit 2
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.invalid GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.invalid
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/scripts" "$work/features" "$work/tools" || exit 2
cd "$work" || exit 2
cp "$root/scripts/check-regressions.sh" "$root/scripts/newly-enforced-scenarios.sh" "$root/scripts/list-files.sh" scripts/ || exit 2
cp -R "$root/tools/go.mod" "$root/tools/scenarios" tools/ || exit 2
# The stub of the acceptance tests marks that they run, and exits with $STUB_EXIT.
printf '#!/bin/sh\necho run >>.git/runs\nexit "${STUB_EXIT:-0}"\n' >scripts/test-acceptance.sh && chmod +x scripts/test-acceptance.sh || exit 2
printf 'Feature: F\n\n  @skip\n  @sha:75928eaccc55\n  Scenario: A\n    Given x\n' >features/a.feature || exit 2
git init -q -b master && git add . && git commit -q -m base && git switch -q -c task || exit 2
failures=0
# expect runs the check on what the working tree holds, compares its exit code and how often the acceptance tests ran, and puts the tree back.
expect() {
	: >.git/runs || exit 2
	scripts/check-regressions.sh >.git/out 2>&1
	actual=$?
	runs=$(wc -l <.git/runs)
	if [ "$actual" -eq "$1" ] && [ "$runs" -eq "$2" ]; then
		echo "PASS check-regressions.sh: $3"
	else
		echo "FAIL check-regressions.sh: $3: exit $actual with $runs runs, expected exit $1 with $2 runs"
		cat .git/out
		failures=$((failures + 1))
	fi
	git reset -q --hard master && git clean -q -fd || exit 2
}

sed -i.bak '/@skip/d' features/a.feature && rm features/a.feature.bak || exit 2
expect 0 1 "a scenario whose @skip is removed runs them"

sed -i.bak '/@skip/d' features/a.feature && rm features/a.feature.bak && git commit -q -a -m enforce || exit 2
expect 0 1 "a scenario whose @skip is removed in a commit runs them"

sed -i.bak '/@skip/d' features/a.feature && rm features/a.feature.bak || exit 2
STUB_EXIT=1 expect 1 1 "a newly enforced scenario that fails exits 1"

printf 'Feature: F\n\n  @skip\n  Scenario: B\n    Given y\n\n  @sha:75928eaccc55\n  Scenario: A\n    Given x\n' >features/a.feature || exit 2
expect 0 1 "a scenario whose @skip is removed below a new skipped one runs them"

printf 'Feature: F\n\n  @skip\n  @sha:75928eaccc55\n  Scenario: A\n    Given y\n' >features/a.feature || exit 2
expect 0 0 "a changed scenario that stays skipped does not run them"

printf 'Feature: G\n\n  @skip\n  Scenario: B\n    Given y\n' >features/b.feature || exit 2
expect 0 0 "a new skipped scenario does not run them"

printf 'package main\n' >main.go || exit 2
expect 0 1 "a new file outside the features runs them"

printf '\n' >>scripts/list-files.sh || exit 2
expect 0 1 "a changed file outside the features runs them"

scripts/newly-enforced-scenarios.sh no-such-commit >.git/out 2>&1
unknown=$?
[ "$unknown" -eq 2 ] && echo "PASS newly-enforced-scenarios.sh: a base that is not there exits 2" || { echo "FAIL newly-enforced-scenarios.sh: a base that is not there exits $unknown"; failures=$((failures + 1)); }

[ "$failures" -eq 0 ]
