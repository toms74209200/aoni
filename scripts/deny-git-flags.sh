#!/bin/sh
set -u

root=$(dirname "$0")/..
bin=$(mktemp -d) || exit 1
trap 'rm -rf "$bin"' EXIT

go build -C "$root/tools" -o "$bin/gitflags" ./gitflags || { echo "deny-git-flags: cannot build the check" >&2; exit 1; }
"$bin/gitflags"
