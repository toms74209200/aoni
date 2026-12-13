//go:build small

package main

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestDeniedConfig(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		want  []string
	}{
		{name: "when Denied with git -c alone then returns nothing", words: []string{"git", "-c"}, want: nil},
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

func TestDeniedConfigAroundWords(t *testing.T) {
	tests := []struct {
		name  string
		words func(a, b string) []string
		want  func(a, b string) []string
	}{
		{name: "when Denied with git -c of the hooks path then returns it", words: func(a, b string) []string {
			return []string{"git", "-c", "core.hooksPath=" + a, "commit", "-m", b}
		}, want: func(a, _ string) []string { return []string{"git -c core.hooksPath=" + a} }},
		{name: "when Denied with git -c of the hooks path in other letter cases then returns it", words: func(a, b string) []string {
			return []string{"git", "-c", "CORE.HOOKSPATH=" + a, "commit", "-m", b}
		}, want: func(a, _ string) []string { return []string{"git -c CORE.HOOKSPATH=" + a} }},
		{name: "when Denied with git running an alias of git commit -n then returns -n", words: func(a, b string) []string {
			return []string{"git", "-c", "alias." + a + "=commit -n", a, "-m", b}
		}, want: func(string, string) []string { return []string{"git commit -n"} }},
		{name: "when Denied with git running an alias of git push -f then returns -f", words: func(a, b string) []string {
			return []string{"git", "-c", "alias." + a + "=push -f", a, b}
		}, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with git running an alias of another alias then returns the flag of the last", words: func(a, b string) []string {
			return []string{"git", "-c", "alias." + a + "=" + b, "-c", "alias." + b + "='push' '-f'", a}
		}, want: func(string, string) []string { return []string{"git push -f"} }},
		{name: "when Denied with git running an alias of itself then returns nothing", words: func(a, b string) []string {
			return []string{"git", "-c", "alias." + a + "=" + a + " " + b, a}
		}, want: func(string, string) []string { return nil }},
		{name: "when Denied with git running another command than its alias then returns nothing", words: func(a, b string) []string {
			return []string{"git", "-c", "alias." + a + "=push -f", "push", b}
		}, want: func(string, string) []string { return nil }},
		{name: "when Denied with GIT_CONFIG_PARAMETERS of the hooks path then returns it", words: func(a, b string) []string {
			return []string{"GIT_CONFIG_PARAMETERS='alias." + a + "'='" + b + "' 'core.hooksPath'='" + a + "'", "git", "commit", "-m", b}
		}, want: func(a, b string) []string {
			return []string{"GIT_CONFIG_PARAMETERS='alias." + a + "'='" + b + "' 'core.hooksPath'='" + a + "'"}
		}},
		{name: "when Denied with GIT_CONFIG_PARAMETERS of another setting then returns nothing", words: func(a, b string) []string {
			return []string{"GIT_CONFIG_PARAMETERS='core." + a + "'='" + b + "'", "git", "commit", "-m", b}
		}, want: func(string, string) []string { return nil }},
		{name: "when Denied with GIT_CONFIG_COUNT of the hooks path then returns its key", words: func(a, b string) []string {
			return []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_" + a + "=core.hooksPath", "GIT_CONFIG_VALUE_" + a + "=" + b, "git", "commit", "-m", b}
		}, want: func(a, _ string) []string { return []string{"GIT_CONFIG_KEY_" + a + "=core.hooksPath"} }},
		{name: "when Denied with a git config assignment of the hooks path alone then returns it", words: func(a, _ string) []string {
			return []string{"GIT_CONFIG_KEY_" + a + "=core.hooksPath"}
		}, want: func(a, _ string) []string { return []string{"GIT_CONFIG_KEY_" + a + "=core.hooksPath"} }},
		{name: "when Denied with git running an empty alias then returns nothing", words: func(a, b string) []string {
			return []string{"git", "-c", "alias." + a + "=", a, b}
		}, want: func(string, string) []string { return nil }},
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
