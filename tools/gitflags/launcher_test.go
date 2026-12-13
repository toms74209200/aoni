//go:build small

package main

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestRunnersAroundWords(t *testing.T) {
	tests := []struct {
		name    string
		command string
		args    func(a, b string) []string
		want    func(a, b string) []string
	}{
		{name: "when runners with env then returns the words after its options", command: "env", args: func(a, b string) []string {
			return []string{"-i", "-u", a, "--chdir", b, "A=" + a, "git", "push", "-f"}
		}, want: func(a, _ string) []string { return []string{"A=" + a, "git", "push", "-f"} }},
		{name: "when runners with command then returns the words after its options", command: "command", args: func(a, _ string) []string { return []string{"-p", "git", "commit", "-n", "-m", a} }, want: func(a, _ string) []string {
			return []string{"git", "commit", "-n", "-m", a}
		}},
		{name: "when runners with exec then returns the words after its options", command: "exec", args: func(a, _ string) []string { return []string{"-a", a, "git", "push", "-f"} }, want: func(string, string) []string { return []string{"git", "push", "-f"} }},
		{name: "when runners with nohup then returns the words after it", command: "nohup", args: func(a, b string) []string { return []string{a, "-f", b} }, want: func(a, b string) []string { return []string{a, "-f", b} }},
		{name: "when runners with time then returns the words after its options", command: "time", args: func(a, b string) []string { return []string{"-p", a, b} }, want: func(a, b string) []string { return []string{a, b} }},
		{name: "when runners with xargs then returns the words after its options", command: "xargs", args: func(a, b string) []string {
			return []string{"-0n", a, "--max-procs", b, "--null", "git", "push", "-f"}
		}, want: func(string, string) []string { return []string{"git", "push", "-f"} }},
		{name: "when runners with a wrapper ending its options with -- then returns the words after them", command: "exec", args: func(a, b string) []string { return []string{"-a" + a, "--", "-f", b} }, want: func(_, b string) []string {
			return []string{"-f", b}
		}},
		{name: "when runners with a wrapper alone then returns no words", command: "xargs", args: func(a, _ string) []string { return []string{"-n", a} }, want: func(string, string) []string { return []string{} }},
		{name: "when runners with an sh command string then returns its commands", command: "sh", args: func(a, b string) []string { return []string{"-c", "git push -f " + a + " " + b} }, want: func(a, b string) []string {
			return []string{"git", "push", "-f", a, b}
		}},
		{name: "when runners with a bash command string then returns its commands", command: "bash", args: func(a, b string) []string { return []string{"-c", "git push -f " + a + " " + b} }, want: func(a, b string) []string {
			return []string{"git", "push", "-f", a, b}
		}},
		{name: "when runners with a dash command string then returns its commands", command: "dash", args: func(a, b string) []string { return []string{"-c", "git push -f " + a + " " + b} }, want: func(a, b string) []string {
			return []string{"git", "push", "-f", a, b}
		}},
		{name: "when runners with a ksh command string then returns its commands", command: "ksh", args: func(a, b string) []string { return []string{"-c", "git push -f " + a + " " + b} }, want: func(a, b string) []string {
			return []string{"git", "push", "-f", a, b}
		}},
		{name: "when runners with a zsh command string then returns its commands", command: "zsh", args: func(a, b string) []string { return []string{"-c", "git push -f " + a + " " + b} }, want: func(a, b string) []string {
			return []string{"git", "push", "-f", a, b}
		}},
		{name: "when runners with a shell command string after options then returns its commands", command: "bash", args: func(a, b string) []string {
			return []string{"-o", a, "-lc", "git commit -n -m " + b, a}
		}, want: func(_, b string) []string { return []string{"git", "commit", "-n", "-m", b} }},
		{name: "when runners with a shell running a file then returns nothing", command: "bash", args: func(a, _ string) []string { return []string{"-o", "-c", a, "git push -f"} }, want: func(string, string) []string { return nil }},
		{name: "when runners with a shell -c alone then returns nothing", command: "sh", args: func(string, string) []string { return []string{"-c"} }, want: func(string, string) []string { return nil }},
		{name: "when runners with eval of one word then returns its commands", command: "eval", args: func(a, _ string) []string { return []string{a + " && git push -f"} }, want: func(a, _ string) []string {
			return []string{a, "git", "push", "-f"}
		}},
		{name: "when runners with eval of several words then returns their command", command: "eval", args: func(a, _ string) []string { return []string{"git", "push", "-f", a} }, want: func(a, _ string) []string {
			return []string{"git", "push", "-f", a}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := func(x, y uint64) bool {
				a, b := fmt.Sprint(x), fmt.Sprint(y)

				got := runners[tt.command](append([]string{tt.command}, tt.args(a, b)...), func(words []string) []string { return words })

				return reflect.DeepEqual(got, tt.want(a, b))
			}

			if err := quick.Check(run, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
