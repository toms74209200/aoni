#!/bin/sh
set -u

root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
strace -qq -o /dev/null true || { echo "test-small: strace cannot trace processes here" >&2; exit 2; }
mkdir -p out || exit 2
run=$(mktemp -d "$root/out/small-run.XXXXXX") || exit 2
mkdir "$run/traces" || exit 2
TZ= CGO_ENABLED=0 TRACE_DIR=$run/traces go test -tags=small -exec "$root/scripts/trace-exec.sh" -coverpkg=./... -coverprofile="$run/small.cover" ./...
status=$?
if [ -f "$run/small.cover" ]; then
	mv -f "$run/small.cover" out/small.cover || exit 2
else
	rm -f out/small.cover || exit 2
fi
if [ -d out/traces ] && [ ! -L out/traces ]; then
	rm -rf out/traces || exit 2
fi
ln -s "${run#"$root"/out/}/traces" "$run.link" || exit 2
mv -T "$run.link" out/traces || exit 2
find out -maxdepth 1 -name 'small-run.*' -mmin +60 ! -path "out/${run#"$root"/out/}" -exec rm -rf {} + 2>/dev/null || echo "test-small: cannot clean up every old run under out/" >&2
exit $status
