//go:build small

package main

import (
	"reflect"
	"testing"
)

func TestCommands(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    [][]string
	}{
		{name: "when Commands with an empty command then returns nothing", command: "", want: nil},
		{name: "when Commands with one command then returns its words", command: "git push -u origin task", want: [][]string{{"git", "push", "-u", "origin", "task"}}},
		{name: "when Commands with quoted words then returns them unquoted", command: `git commit -m "a \"b\" c" -m 'd -n'`, want: [][]string{{"git", "commit", "-m", `a "b" c`, "-m", "d -n"}}},
		{name: "when Commands with an empty quoted word then returns it", command: `git commit -m ""`, want: [][]string{{"git", "commit", "-m", ""}}},
		{name: "when Commands with escaped characters then returns them", command: "git commit -m a\\ b\\\n-n", want: [][]string{{"git", "commit", "-m", "a b-n"}}},
		{name: "when Commands with separators then returns each command", command: "a 1; b 2 && c 3 || d 4 | e 5 & f 6\ng 7", want: [][]string{{"a", "1"}, {"b", "2"}, {"c", "3"}, {"d", "4"}, {"e", "5"}, {"f", "6"}, {"g", "7"}}},
		{name: "when Commands with a substitution then returns its command", command: "echo $(git push -f) `git push -f`", want: [][]string{{"git", "push", "-f"}, {"echo", ""}, {"git", "push", "-f"}}},
		{name: "when Commands with a substitution in double quotes then returns its command", command: `echo "a $(git push -f "b") c" d`, want: [][]string{{"git", "push", "-f", "b"}, {"echo", "a  c", "d"}}},
		{name: "when Commands with a heredoc in a quoted substitution then returns the words without its body", command: "gh issue create --label task --body \"$(cat <<'EOF'\nsay \"git push -f\"\ngit push -f\nEOF\n)\"\ngit push", want: [][]string{{"cat"}, {"gh", "issue", "create", "--label", "task", "--body", ""}, {"git", "push"}}},
		{name: "when Commands with redirections then returns the words without their targets", command: "git push 2>&1 >out &>all >>log <in >| f", want: [][]string{{"git", "push", "2"}}},
		{name: "when Commands with a herestring then returns the words without it", command: "git commit -F - <<< '-n'", want: [][]string{{"git", "commit", "-F", "-"}}},
		{name: "when Commands with a heredoc then returns the words without its body", command: "git commit -F - <<'EOF'\ngit push -f\nEOF\ngit push", want: [][]string{{"git", "commit", "-F", "-"}, {"git", "push"}}},
		{name: "when Commands with a heredoc stripping tabs then returns the words without its body", command: "cat <<-EOF\n\tgit push -f\n\tEOF\ngit push", want: [][]string{{"cat"}, {"git", "push"}}},
		{name: "when Commands with a comment then returns the words before it", command: "git push # -f\ngit commit a#b", want: [][]string{{"git", "push"}, {"git", "commit", "a#b"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Commands(tt.command)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDenied(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		want  []string
	}{
		{name: "when Denied with git push of a new branch then returns nothing", words: []string{"git", "push", "-u", "origin", "task"}, want: nil},
		{name: "when Denied with a bare git push then returns nothing", words: []string{"git", "push"}, want: nil},
		{name: "when Denied with git commit of a message then returns nothing", words: []string{"git", "commit", "-m", "msg"}, want: nil},
		{name: "when Denied with git commit of a message from stdin then returns nothing", words: []string{"git", "commit", "-F", "-"}, want: nil},
		{name: "when Denied with git commit of a message that reads as a flag then returns nothing", words: []string{"git", "commit", "-m", "-n", "--message", "--no-verify", "-mn"}, want: nil},
		{name: "when Denied with git push dry run then returns nothing", words: []string{"git", "push", "-n", "--force-if-includes", "--no-force-with-lease"}, want: nil},
		{name: "when Denied with another command then returns nothing", words: []string{"echo", "git", "push", "-f"}, want: nil},
		{name: "when Denied with another git subcommand then returns nothing", words: []string{"git", "log", "-n", "1"}, want: nil},
		{name: "when Denied with git alone then returns nothing", words: []string{"git", "-C", "dir"}, want: nil},
		{name: "when Denied with git commit --no-verify after a message then returns it", words: []string{"git", "commit", "-m", "msg", "--no-verify"}, want: []string{"git commit --no-verify"}},
		{name: "when Denied with an abbreviated --no-verify then returns it", words: []string{"git", "commit", "--no-verif"}, want: []string{"git commit --no-verif"}},
		{name: "when Denied with git commit -n after a cluster taking a message then returns it", words: []string{"git", "commit", "-am", "msg", "-n"}, want: []string{"git commit -n"}},
		{name: "when Denied with git commit -nm then returns -n", words: []string{"git", "commit", "-nm", "msg"}, want: []string{"git commit -n"}},
		{name: "when Denied with git commit -qn then returns -n", words: []string{"git", "commit", "-qn"}, want: []string{"git commit -n"}},
		{name: "when Denied with git push --force after a refspec then returns it", words: []string{"git", "push", "origin", "main", "--force"}, want: []string{"git push --force"}},
		{name: "when Denied with git push --force-with-lease of a value then returns it", words: []string{"git", "push", "--force-with-lease=main:abc"}, want: []string{"git push --force-with-lease=main:abc"}},
		{name: "when Denied with git push -fu then returns -f", words: []string{"git", "push", "-fu", "origin", "task"}, want: []string{"git push -f"}},
		{name: "when Denied with git push of a + refspec then returns it", words: []string{"git", "push", "origin", "+main"}, want: []string{"git push +main"}},
		{name: "when Denied with git push of a + refspec after -- then returns it", words: []string{"git", "push", "--", "origin", "+main"}, want: []string{"git push +main"}},
		{name: "when Denied with git push --no-verify then returns it", words: []string{"git", "push", "--no-verify"}, want: []string{"git push --no-verify"}},
		{name: "when Denied with git push of a push option then returns nothing for its value", words: []string{"git", "push", "-o", "-f", "--push-option", "+x", "origin"}, want: nil},
		{name: "when Denied with git global options then returns the flag after them", words: []string{"/usr/bin/git", "-C", "dir", "-c", "a=b", "--no-pager", "push", "-f"}, want: []string{"git push -f"}},
		{name: "when Denied with environment assignments then returns the flag after them", words: []string{"A=1", "B=2", "git", "commit", "-n"}, want: []string{"git commit -n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Denied(tt.words)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
