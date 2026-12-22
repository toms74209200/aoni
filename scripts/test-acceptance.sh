#!/bin/sh
set -u

root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
mkdir -p "$root/out" || exit 2
cover=$(mktemp -d) || exit 2
bin=$(mktemp -d) || { rm -rf "$cover"; exit 2; }
trap 'rm -rf "$cover" "$bin"' EXIT
go build -cover -o "$bin/aoni" . || exit 2
GOCOVERDIR=$cover uv run --directory "$root/tests/acceptance" pytest -n auto --dist worksteal --aoni-bin="$bin/aoni" "$@"
status=$?
[ $status -eq 5 ] && { echo "test-acceptance: no scenario to run yet" >&2; exit 0; }
go tool covdata percent -i="$cover" || exit 2
go tool covdata textfmt -i="$cover" -o "$root/out/acceptance.cover" || exit 2
funcs=$(go tool cover -func="$root/out/acceptance.cover") || exit 2
printf '%s\n' "$funcs" | tail -n 1
exit $status
