//go:build small

package change

import (
	"strings"
	"testing"
	"testing/quick"
)

func TestParseCreationProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseCreation with newer entries above the oldest then returns the oldest", property: func(oldest string, newer []string) bool {
			oldest = strings.ReplaceAll(oldest, "\n", " ")
			entries := make([]string, 0, len(newer)+1)
			for _, entry := range newer {
				entries = append(entries, strings.ReplaceAll(entry, "\n", " "))
			}
			return ParseCreation(strings.Join(append(entries, oldest), "\n")+"\n") == Creation(oldest)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseCreation(t *testing.T) {
	tests := []struct {
		name   string
		reflog string
		want   Creation
	}{
		{name: "when ParseCreation with no reflog then returns the empty creation", reflog: "", want: ""},
		{name: "when ParseCreation with one entry then returns it", reflog: "e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD\n", want: "e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"},
		{name: "when ParseCreation with a commit above the creation then returns the creation", reflog: "aaba aoni <aoni@example.com> refs/heads/add-greeting@{1700000100 +0000} commit: Greet the user\ne6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD\n", want: "e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"},
		{name: "when ParseCreation with an entry lacking the final newline then returns it whole", reflog: "e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", want: "e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCreation(tt.reflog)

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
