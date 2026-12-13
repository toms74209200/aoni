#!/bin/sh
set -u

root=$(git rev-parse --show-toplevel) || exit 2
uv run --directory "$root/tests/acceptance" pytest "$@"
status=$?
[ $status -eq 5 ] && { echo "test-acceptance: no scenario to run yet" >&2; exit 0; }
exit $status
