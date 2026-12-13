#!/bin/bash
set -u

root=$(git rev-parse --show-toplevel) || exit 2
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/scripts" || exit 2
cp "$root/scripts/deny-git-flags.sh" "$work/scripts/" || exit 2
cp -R "$root/tools" "$work/tools" || exit 2
main="$work/tools/gitflags/main.go"
cp "$main" "$work/main.go" || exit 2
failures=0
expect() {
	expected=$1
	command=$2
	printf '{"tool_input":{"command":"%s"}}' "$command" | "$work/scripts/deny-git-flags.sh" >"$work/log" 2>&1
	actual=$?
	[ "$actual" -eq "$expected" ] || { echo "FAIL deny-git-flags.sh with $state on '$command': exit $actual, expected $expected"; cat "$work/log"; failures=$((failures + 1)); }
}
state="an unbuildable check and no good build"
echo "func broken(" >>"$main" || exit 2
expect 2 "git status"
state="a panicking check and no good build"
sed 's/^func main() {$/&\
	panic("broken")/' "$work/main.go" >"$main" || exit 2
expect 2 "git status"
state="a working check"
cp "$work/main.go" "$main" || exit 2
expect 0 "git status"
expect 2 "git commit -n"
state="an unbuildable check after a good build"
echo "func broken(" >>"$main" || exit 2
expect 0 "git status"
expect 2 "git commit -n"
state="a panicking check after a good build"
sed 's/^func main() {$/&\
	panic("broken")/' "$work/main.go" >"$main" || exit 2
expect 0 "git status"
expect 2 "git commit -n"
state="a newer check that allows every command"
sed 's/^func main() {$/&\
	os.Exit(0)/' "$work/main.go" >"$main" || exit 2
expect 0 "git commit -n"
state="an unbuildable check after a newer good build"
echo "func broken(" >>"$main" || exit 2
expect 0 "git commit -n"
[ $failures -eq 0 ] && echo "deny-git-flags: all cases pass"
[ $failures -eq 0 ]
