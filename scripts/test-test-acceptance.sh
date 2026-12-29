#!/bin/bash
set -u

root=$(git rev-parse --show-toplevel) || exit 2
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin" || exit 2
cat >"$work/bin/go" <<'EOF' || exit 2
#!/bin/sh
exit 0
EOF
# The stub of uv marks that the scenarios run, then waits for $STUB_GATE
# when it is set, and exits with $STUB_EXIT.
cat >"$work/bin/uv" <<'EOF' || exit 2
#!/bin/sh
echo run >>"$STUB_RUNS"
while [ -n "${STUB_GATE:-}" ] && [ ! -e "$STUB_GATE" ]; do sleep 0.05; done
exit "${STUB_EXIT:-0}"
EOF
chmod +x "$work/bin/go" "$work/bin/uv" || exit 2
export PATH="$work/bin:$PATH" STUB_RUNS="$work/runs"
failures=0
fail() {
	echo "FAIL test-acceptance.sh: $*"
	failures=$((failures + 1))
}
pass() {
	echo "PASS test-acceptance.sh: $*"
}
# fresh makes a new empty repository holding only a copy of test-acceptance.sh, and enters it.
fresh() {
	repo="$work/$1"
	mkdir -p "$repo/scripts" || exit 2
	cp "$root/scripts/test-acceptance.sh" "$repo/scripts/" || exit 2
	git -C "$repo" init -q || exit 2
	cd "$repo" || exit 2
	: >"$STUB_RUNS" || exit 2
}
# started waits until the scenarios have started $1 times.
started() {
	for _ in $(seq 200); do
		[ "$(wc -l <"$STUB_RUNS")" -ge "$1" ] && return
		sleep 0.05
	done
	echo "test-test-acceptance: the scenarios did not start $1 times" >&2
	exit 2
}

fresh twice
STUB_GATE="$work/gate-twice" scripts/test-acceptance.sh >/dev/null 2>&1 &
first=$!
started 1
scripts/test-acceptance.sh >/dev/null 2>"$work/err"
second=$?
touch "$work/gate-twice" || exit 2
wait "$first"
[ "$second" -eq 2 ] && [ "$(wc -l <"$STUB_RUNS")" -eq 1 ] && pass "a second run in the working tree does not start" || fail "a second run in the working tree exited $second, with $(wc -l <"$STUB_RUNS") runs of the scenarios"
grep -q "started by the process $first still run" "$work/err" && pass "a second run names the process of the first" || fail "a second run said $(cat "$work/err"), not the process $first"

scripts/test-acceptance.sh >/dev/null 2>&1
after=$?
[ "$after" -eq 0 ] && pass "a run after the first ended starts" || fail "a run after the first ended exited $after"

fresh killed
STUB_GATE="$work/gate-killed" setsid scripts/test-acceptance.sh >/dev/null 2>&1 &
started 1
kill -KILL -- "-$(cat out/acceptance.lock)" || {
	touch "$work/gate-killed" && wait
	echo "test-test-acceptance: cannot kill the run" >&2
	exit 2
}
wait 2>/dev/null
scripts/test-acceptance.sh >/dev/null 2>&1
killed=$?
[ "$killed" -eq 0 ] && pass "a run after a killed one starts" || fail "a run after a killed one exited $killed"

fresh one
STUB_GATE="$work/gate-one" scripts/test-acceptance.sh >/dev/null 2>&1 &
started 1
fresh other
scripts/test-acceptance.sh >/dev/null 2>&1
other=$?
touch "$work/gate-one" || exit 2
wait
[ "$other" -eq 0 ] && pass "a run in another working tree starts" || fail "a run in another working tree exited $other"

fresh unlockable
printf '#!/bin/sh\nexit 1\n' >"$work/bin/flock" && chmod +x "$work/bin/flock" || exit 2
scripts/test-acceptance.sh >/dev/null 2>"$work/err"
unlockable=$?
rm "$work/bin/flock" || exit 2
[ "$unlockable" -eq 2 ] && grep -q "cannot lock" "$work/err" && pass "a run that cannot lock says so" || fail "a run that cannot lock exited $unlockable and said $(cat "$work/err")"

fresh failing
STUB_EXIT=1 scripts/test-acceptance.sh >/dev/null 2>&1
failing=$?
[ "$failing" -eq 1 ] && pass "a run whose scenarios fail exits 1" || fail "a run whose scenarios fail exited $failing"

[ "$failures" -eq 0 ]
