#!/bin/sh
set -u

[ $# -eq 1 ] || { echo "usage: newly-enforced-scenarios.sh <base>" >&2; exit 2; }
root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
mkdir "$work/base" || exit 2
go build -C tools -o "$work/scenarios" ./scenarios || { echo "newly-enforced-scenarios: cannot build tools/scenarios" >&2; exit 2; }
git archive -o "$work/base.tar" "$1" features || { echo "newly-enforced-scenarios: cannot read the features of $1" >&2; exit 2; }
tar -xf "$work/base.tar" -C "$work/base" || exit 2
(cd "$work/base" && find features -name '*.feature') >"$work/base.list" || exit 2
scripts/list-files.sh 'features/*.feature' >"$work/now.list" || exit 2
(cd "$work/base" && "$work/scenarios" --enforced <"$work/base.list") >"$work/base.enforced" || exit 2
"$work/scenarios" --enforced <"$work/now.list" >"$work/now.enforced" || exit 2
sort -o "$work/base.enforced" "$work/base.enforced" || exit 2
sort -o "$work/now.enforced" "$work/now.enforced" || exit 2
comm -13 "$work/base.enforced" "$work/now.enforced"
