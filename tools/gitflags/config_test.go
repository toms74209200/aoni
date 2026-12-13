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
