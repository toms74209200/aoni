#!/bin/bash
set -u

root=$(git rev-parse --show-toplevel) || exit 2
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin" || exit 2
cat >"$work/bin/strace" <<'EOF' || exit 2
#!/bin/sh
exit 0
EOF
# The stub of go test writes $STUB_PROFILE as the profile in two halves,
# waiting between them for $STUB_GATE when it is set, writes $STUB_MARK
# into the traces, ages its run directory when $STUB_AGE is set, and exits
# with $STUB_EXIT.
cat >"$work/bin/go" <<'EOF' || exit 2
#!/bin/sh
profile=
for arg in "$@"; do
	case $arg in -coverprofile=*) profile=${arg#-coverprofile=} ;; esac
done
[ -n "${STUB_MARK:-}" ] && echo "$STUB_MARK" >"$TRACE_DIR/mark"
[ -n "${STUB_AGE:-}" ] && touch -d "$STUB_AGE" "$(dirname "$TRACE_DIR")"
[ -n "${STUB_PROFILE:-}" ] && head -n 1 "$STUB_PROFILE" >"$profile"
if [ -n "${STUB_GATE:-}" ]; then
	touch "$STUB_GATE.half"
	while [ ! -e "$STUB_GATE" ]; do sleep 0.05; done
fi
[ -n "${STUB_PROFILE:-}" ] && tail -n +2 "$STUB_PROFILE" >>"$profile"
exit "${STUB_EXIT:-0}"
EOF
chmod +x "$work/bin/strace" "$work/bin/go" || exit 2
export PATH="$work/bin:$PATH"
printf 'mode: set\na.go:1.1,2.2 1 1\n' >"$work/last.cover" || exit 2
printf 'mode: set\nb.go:1.1,2.2 1 0\nb.go:3.1,4.2 1 1\n' >"$work/new.cover" || exit 2
failures=0
fail() {
	echo "FAIL test-small.sh: $*"
	failures=$((failures + 1))
}
pass() {
	echo "PASS test-small.sh: $*"
}
# fresh makes a new empty repository holding only a copy of test-small.sh, and enters it.
fresh() {
	repo="$work/$1"
	mkdir -p "$repo/scripts" || exit 2
	cp "$root/scripts/test-small.sh" "$repo/scripts/" || exit 2
	git -C "$repo" init -q || exit 2
	cd "$repo" || exit 2
}
run() {
	scripts/test-small.sh >"$work/out" 2>&1
}

fresh whole
mkdir -p out && cp "$work/last.cover" out/small.cover || exit 2
STUB_PROFILE="$work/new.cover" STUB_GATE="$work/gate-whole" run &
runner=$!
while [ ! -e "$work/gate-whole.half" ] && kill -0 "$runner" 2>/dev/null; do sleep 0.05; done
during=$(cat out/small.cover 2>/dev/null)
touch "$work/gate-whole" || exit 2
wait "$runner"
if [ "$during" != "$(cat "$work/last.cover")" ]; then
	fail "a reader during a run sees no whole last profile: $during"
elif ! cmp -s out/small.cover "$work/new.cover"; then
	fail "a reader after a run sees no whole new profile"
else
	pass "a reader sees only a whole profile, the last or the new one"
fi

fresh none
mkdir -p out && cp "$work/last.cover" out/small.cover || exit 2
run
if [ -e out/small.cover ]; then fail "a run that leaves no profile leaves out/small.cover"; else pass "a run that leaves no profile leaves no out/small.cover"; fi

fresh olddir
mkdir -p out/traces && touch out/traces/old.trace || exit 2
STUB_MARK=new run
if [ -L out/traces ] && [ "$(cat out/traces/mark 2>/dev/null)" = new ]; then pass "an old out/traces directory is replaced by the link"; else fail "an old out/traces directory is not replaced by the link"; fi

fresh latest
STUB_MARK=first STUB_GATE="$work/gate-latest" run &
runner=$!
while [ ! -e "$work/gate-latest.half" ] && kill -0 "$runner" 2>/dev/null; do sleep 0.05; done
STUB_MARK=second run
touch "$work/gate-latest" || exit 2
wait "$runner"
if [ "$(cat out/traces/mark 2>/dev/null)" = first ]; then pass "out/traces points at the traces of the run that finished last"; else fail "out/traces points at $(readlink out/traces), not at the run that finished last"; fi

fresh cleanup
mkdir -p out/small-run.old out/small-run.recent || exit 2
touch -d '61 minutes ago' out/small-run.old || exit 2
touch -d '59 minutes ago' out/small-run.recent || exit 2
STUB_AGE='2 hours ago' run
current=out/$(dirname "$(readlink out/traces)")
if [ -e out/small-run.old ]; then
	fail "a run directory older than 60 minutes is kept"
elif [ ! -d out/small-run.recent ]; then
	fail "a run directory younger than 60 minutes is removed"
elif [ ! -d "$current/traces" ]; then
	fail "the current run directory is removed"
else
	pass "old run directories are removed, and the current one is kept"
fi

for code in 0 1 3; do
	fresh "exit$code"
	STUB_EXIT=$code run
	actual=$?
	if [ "$actual" -eq "$code" ]; then pass "exits $code when go test exits $code"; else fail "exits $actual when go test exits $code"; cat "$work/out"; fi
done

[ $failures -eq 0 ] && echo "test-small: all cases pass"
[ $failures -eq 0 ]
