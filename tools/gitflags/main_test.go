//go:build small

package main

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"testing/quick"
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
		{name: "when Commands with redirections then returns the words without their targets", command: "git push 2>&1 >out &>all >>log <in >| f", want: [][]string{{"git", "push", "2"}}},
		{name: "when Commands with a herestring then returns the words without it", command: "git commit -F - <<< '-n'", want: [][]string{{"git", "commit", "-F", "-"}}},
		{name: "when Commands with a heredoc then returns the words without its body", command: "git commit -F - <<'EOF'\ngit push -f\nEOF\ngit push", want: [][]string{{"git", "commit", "-F", "-"}, {"git", "push"}}},
		{name: "when Commands with a heredoc stripping tabs then returns the words without its body", command: "cat <<-EOF\n\tgit push -f\n\tEOF\ngit push", want: [][]string{{"cat"}, {"git", "push"}}},
		{name: "when Commands with ANSI-C quoted words then returns them unescaped", command: `git push $'-f' $'\x2d\146' $'\'a\\b' $'\q'`, want: [][]string{{"git", "push", "-f", "-f", `'a\b`, `\q`}}},
		{name: "when Commands with a comment then returns the words before it", command: "git push # -f\ngit commit a#b", want: [][]string{{"git", "push"}, {"git", "commit", "a#b"}}},
		{name: "when Commands with a line continuation between words then returns one command", command: "git push \\\n-f", want: [][]string{{"git", "push", "-f"}}},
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

func TestCommandsAroundWords(t *testing.T) {
	tests := []struct {
		name    string
		command func(a, b string) string
		want    func(a, b string) [][]string
	}{
		{name: "when Commands with a substitution then returns its command", command: func(a, _ string) string { return a + " $(git push -f) `git push -f`" }, want: func(a, _ string) [][]string {
			return [][]string{{"git", "push", "-f"}, {a, ""}, {"git", "push", "-f"}}
		}},
		{name: "when Commands with a substitution in double quotes then returns its command", command: func(a, b string) string { return a + ` "` + b + ` $(git push -f "` + b + `") ` + b + `" ` + a }, want: func(a, b string) [][]string {
			return [][]string{{"git", "push", "-f", b}, {a, b + "  " + b, a}}
		}},
		{name: "when Commands with a heredoc in a quoted substitution then returns the words without its body", command: func(a, b string) string {
			return a + " " + b + " \"$(" + a + " <<'EOF'\n" + b + " \"git push -f\"\ngit push -f\nEOF\n)\"\ngit push"
		}, want: func(a, b string) [][]string {
			return [][]string{{a}, {a, b, ""}, {"git", "push"}}
		}},
		{name: "when Commands with a subshell in a quoted substitution then returns the command after it", command: func(a, b string) string { return a + ` "$( (` + b + `); git push -f )"` }, want: func(a, b string) [][]string {
			return [][]string{{b}, {"git", "push", "-f"}, {a, ""}}
		}},
		{name: "when Commands with a subshell in a substitution then returns the command after it", command: func(a, b string) string { return "$( (" + a + " " + b + ") && git push -f ) " + a }, want: func(a, b string) [][]string {
			return [][]string{{a, b}, {"git", "push", "-f"}, {"", a}}
		}},
		{name: "when Commands with an ANSI-C quoted word then returns it unquoted", command: func(a, b string) string { return a + "$'" + b + " " + a + "'" + b }, want: func(a, b string) [][]string {
			return [][]string{{a + b + " " + a + b}}
		}},
		{name: "when Commands with a group then returns its command without the braces", command: func(a, b string) string { return "{ " + a + " " + b + "; }" }, want: func(a, b string) [][]string {
			return [][]string{{a, b}}
		}},
		{name: "when Commands with an if then returns its commands without the keywords", command: func(a, b string) string {
			return "if " + a + "; then " + b + "; elif " + b + "; then " + a + "; else " + b + "; fi"
		}, want: func(a, b string) [][]string {
			return [][]string{{a}, {b}, {b}, {a}, {b}}
		}},
		{name: "when Commands with a while loop then returns its commands without the keywords", command: func(a, b string) string { return "while " + a + "; do " + b + "; done" }, want: func(a, b string) [][]string {
			return [][]string{{a}, {b}}
		}},
		{name: "when Commands with an until loop then returns its commands without the keywords", command: func(a, b string) string { return "until " + a + "; do " + b + "; done" }, want: func(a, b string) [][]string {
			return [][]string{{a}, {b}}
		}},
		{name: "when Commands with a negation then returns its command without the bang", command: func(a, b string) string { return "! " + a + " " + b }, want: func(a, b string) [][]string {
			return [][]string{{a, b}}
		}},
		{name: "when Commands with a keyword as an argument then returns it", command: func(a, _ string) string { return a + " if then }" }, want: func(a, _ string) [][]string {
			return [][]string{{a, "if", "then", "}"}}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commands := func(x, y uint64) bool {
				a, b := fmt.Sprint(x), fmt.Sprint(y)

				got := Commands(tt.command(a, b))

				return reflect.DeepEqual(got, tt.want(a, b))
			}

			if err := quick.Check(commands, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestCommandsAmongOthers(t *testing.T) {
	tests := []struct {
		name    string
		command func(a, b string) string
		want    func(a, b string) [][]string
	}{
		{name: "when Commands with a case in a quoted substitution then returns its arms with the command after it", command: func(a, b string) string {
			return a + ` "$(case ` + b + ` in ` + a + `) ` + a + ` ` + b + `;; (` + b + `) ` + b + ` ` + a + `;; esac; git push -f)"`
		}, want: func(a, b string) [][]string {
			return [][]string{{a, b}, {b, a}, {"git", "push", "-f"}, {a, ""}}
		}},
		{name: "when Commands with a nested case in a quoted substitution then returns its arm with the command after it", command: func(a, b string) string {
			return a + ` "$(case ` + b + ` in ` + a + `) case ` + a + ` in ` + b + `) ` + b + ` ` + a + `;; esac;; esac; git push -f)"`
		}, want: func(a, b string) [][]string {
			return [][]string{{b, a}, {"git", "push", "-f"}, {a, ""}}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commands := func(x, y uint64) bool {
				a, b := fmt.Sprint(x), fmt.Sprint(y)

				got := Commands(tt.command(a, b))

				return !slices.ContainsFunc(tt.want(a, b), func(want []string) bool {
					return !slices.ContainsFunc(got, func(command []string) bool { return slices.Equal(command, want) })
				})
			}

			if err := quick.Check(commands, nil); err != nil {
				t.Error(err)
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
		{name: "when Denied with a bare git push then returns nothing", words: []string{"git", "push"}, want: nil},
		{name: "when Denied with git commit of a message from stdin then returns nothing", words: []string{"git", "commit", "-F", "-"}, want: nil},
		{name: "when Denied with git commit of a message that reads as a flag then returns nothing", words: []string{"git", "commit", "-m", "-n", "--message", "--no-verify", "-mn"}, want: nil},
		{name: "when Denied with git push dry run then returns nothing", words: []string{"git", "push", "-n", "--force-if-includes", "--no-force-with-lease"}, want: nil},
		{name: "when Denied with an abbreviated --no-verify then returns it", words: []string{"git", "commit", "--no-verif"}, want: []string{"git commit --no-verif"}},
		{name: "when Denied with git commit -qn then returns -n", words: []string{"git", "commit", "-qn"}, want: []string{"git commit -n"}},
		{name: "when Denied with git commit of a flag after -- then returns nothing", words: []string{"git", "commit", "--", "-n"}, want: nil},
		{name: "when Denied with git push --no-verify then returns it", words: []string{"git", "push", "--no-verify"}, want: []string{"git push --no-verify"}},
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

func TestDeniedAroundWords(t *testing.T) {
	tests := []struct {
		name  string
		words func(a, b string) []string
		want  func(a, b string) []string
	}{
		{name: "when Denied with git push of a new branch then returns nothing", words: func(a, b string) []string { return []string{"git", "push", "-u", a, b} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with git commit of a message then returns nothing", words: func(a, _ string) []string { return []string{"git", "commit", "-m", a} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with another command then returns nothing", words: func(a, _ string) []string { return []string{a, "git", "push", "-f"} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with another git subcommand then returns nothing", words: func(a, _ string) []string { return []string{"git", "log", "-n", a} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with git alone then returns nothing", words: func(a, _ string) []string { return []string{"git", "-C", a} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with git commit --no-verify after a message then returns it", words: func(a, _ string) []string { return []string{"git", "commit", "-m", a, "--no-verify"} }, want: func(string, string) []string { return []string{"git commit --no-verify"} }},
		{name: "when Denied with git commit -n after a cluster taking a message then returns it", words: func(a, _ string) []string { return []string{"git", "commit", "-am", a, "-n"} }, want: func(string, string) []string { return []string{"git commit -n"} }},
		{name: "when Denied with git commit -nm then returns -n", words: func(a, _ string) []string { return []string{"git", "commit", "-nm", a} }, want: func(string, string) []string { return []string{"git commit -n"} }},
		{name: "when Denied with git push --force after a refspec then returns it", words: func(a, b string) []string { return []string{"git", "push", a, b, "--force"} }, want: func(string, string) []string { return []string{"git push --force"} }},
		{name: "when Denied with git push --force-with-lease of a value then returns it", words: func(a, _ string) []string { return []string{"git", "push", "--force-with-lease=" + a} }, want: func(a, _ string) []string { return []string{"git push --force-with-lease=" + a} }},
		{name: "when Denied with git push -fu then returns -f", words: func(a, b string) []string { return []string{"git", "push", "-fu", a, b} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with git push of a + refspec then returns it", words: func(a, b string) []string { return []string{"git", "push", a, "+" + b} }, want: func(_, b string) []string { return []string{"git push +" + b} }},
		{name: "when Denied with git push of a + refspec after -- then returns it", words: func(a, b string) []string { return []string{"git", "push", "--", a, "+" + b} }, want: func(_, b string) []string { return []string{"git push +" + b} }},
		{name: "when Denied with git push of a push option then returns nothing for its value", words: func(a, b string) []string { return []string{"git", "push", "-o", "-f", "--push-option", "+" + a, b} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with git global options then returns the flag after them", words: func(a, b string) []string {
			return []string{"/usr/bin/git", "-C", a, "-c", b, "--no-pager", "push", "-f"}
		}, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with env then returns the flag after its options", words: func(a, b string) []string {
			return []string{"env", "-i", "-u", a, "--chdir", b, "A=" + a, "git", "push", "-f"}
		}, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with command then returns the flag after it", words: func(a, _ string) []string { return []string{"command", "-p", "git", "commit", "-n", "-m", a} }, want: func(string, string) []string { return []string{"git commit -n"} }},
		{name: "when Denied with exec then returns the flag after its options", words: func(a, _ string) []string { return []string{"exec", "-a", a, "git", "push", "-f"} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with nohup then returns the flag after it", words: func(a, b string) []string { return []string{"nohup", "git", "push", "-f", a, b} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with time then returns the flag after its options", words: func(a, b string) []string { return []string{"time", "-p", "git", "push", "-f", a, b} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with xargs then returns the flag after its options", words: func(a, b string) []string {
			return []string{"xargs", "-0n", a, "--max-procs", b, "--null", "git", "push", "-f"}
		}, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with a wrapper ending its options with -- then returns the flag after them", words: func(a, _ string) []string { return []string{"exec", "-a" + a, "--", "git", "push", "-f"} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with a wrapper of another command then returns nothing", words: func(a, _ string) []string { return []string{"env", a, "git", "push", "-f"} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with a wrapper alone then returns nothing", words: func(a, _ string) []string { return []string{"xargs", "-n", a} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with a shell command string then returns the flag in it", words: func(a, b string) []string { return []string{"sh", "-c", a + "; git push -f " + b} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with a shell command string after options then returns the flag in it", words: func(a, b string) []string {
			return []string{"/bin/bash", "-o", a, "-lc", "git commit -n -m " + b, a}
		}, want: func(string, string) []string { return []string{"git commit -n"} }},
		{name: "when Denied with a shell running a file then returns nothing", words: func(a, _ string) []string { return []string{"bash", "-o", "-c", a, "git push -f"} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with a shell command string of another command then returns nothing", words: func(a, _ string) []string { return []string{"sh", "-c", a, "git", "push", "-f"} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with a shell -c alone then returns nothing", words: func(string, string) []string { return []string{"sh", "-c"} }, want: func(string, string) []string { return nil }},
		{name: "when Denied with eval of one word then returns the flag in it", words: func(a, _ string) []string { return []string{"eval", a + " && git push -f"} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with eval of several words then returns the flag in them", words: func(a, _ string) []string { return []string{"eval", "git", "push", "-f", a} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with nested shells then returns the flag in the innermost", words: func(a, _ string) []string { return []string{"env", "sh", "-c", "eval '" + a + "; git push -f'"} }, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with environment assignments then returns the flag after them", words: func(a, b string) []string { return []string{"A=" + a, "B=" + b, "git", "commit", "-n"} }, want: func(string, string) []string { return []string{"git commit -n"} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			denied := func(x, y uint64) bool {
				a, b := fmt.Sprint(x), fmt.Sprint(y)

				got := Denied(tt.words(a, b))

				return reflect.DeepEqual(got, tt.want(a, b))
			}

			if err := quick.Check(denied, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
