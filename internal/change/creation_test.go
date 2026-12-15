//go:build small

package change

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseCreationProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseCreation with newer entries above an oldest entry made from nothing then returns the oldest entry as known", property: func(seconds int64, hash string, rest string, newer []string) bool {
			hash = strings.NewReplacer("\n", "", " ", "").Replace(hash)
			entry := hash + " " + strings.ReplaceAll(rest, "\n", " ")
			lines := make([]string, 0, len(newer)+1)
			for _, line := range newer {
				lines = append(lines, strings.ReplaceAll(line, "\n", " "))
			}
			lines = append(lines, fmt.Sprintf("refs/heads/add-greeting@{%d +0000} %s", seconds, entry))
			got, err := ParseCreation(strings.Join(lines, "\n")+"\n", func(string) (string, error) {
				return hash + "\n", nil
			})
			return got == Known{Entry: entry, Start: Hash(hash), At: seconds} && err == nil
		}},
		{name: "when ParseCreation with an oldest entry made from an earlier value then returns the creation as lost", property: func(seconds int64, hash string, earlier string, rest string) bool {
			hash = strings.NewReplacer("\n", "", " ", "").Replace(hash)
			earlier = "~" + strings.ReplaceAll(earlier, "\n", "")
			got, err := ParseCreation(fmt.Sprintf("refs/heads/add-greeting@{%d +0000} %s %s\n", seconds, hash, strings.ReplaceAll(rest, "\n", " ")), func(string) (string, error) {
				return earlier + "\n", nil
			})
			return got == Lost{} && err == nil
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
		name        string
		reflog      string
		valueBefore map[string]string
		readErr     error
		want        Creation
		wantErr     error
	}{
		{name: "when ParseCreation with no reflog then returns the creation as lost", reflog: "", readErr: errors.New("exit status 128"), want: Lost{}},
		{name: "when ParseCreation with the creation alone then returns it as known", reflog: "refs/heads/add-greeting@{1700000000 +0000} e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD\n", valueBefore: map[string]string{"1699999999 +0000": "e6e7\n"}, want: Known{Entry: "e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}},
		{name: "when ParseCreation with a commit above the creation then returns the creation as known", reflog: "refs/heads/add-greeting@{1700000100 +0900} aaba aoni <aoni@example.com> refs/heads/add-greeting@{1700000100 +0900} commit: Greet the user\nrefs/heads/add-greeting@{1700000000 +0900} e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0900} branch: Created from HEAD\n", valueBefore: map[string]string{"1699999999 +0900": "e6e7\n"}, want: Known{Entry: "e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0900} branch: Created from HEAD", Start: "e6e7", At: 1700000000}},
		{name: "when ParseCreation with the creation lacking the final newline then returns it as known", reflog: "refs/heads/add-greeting@{1700000000 +0000} e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", valueBefore: map[string]string{"1699999999 +0000": "e6e7\n"}, want: Known{Entry: "e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Start: "e6e7", At: 1700000000}},
		{name: "when ParseCreation with only a commit left after every older entry expired then returns the creation as lost", reflog: "refs/heads/add-greeting@{1700000100 +0000} aaba aoni <aoni@example.com> refs/heads/add-greeting@{1700000100 +0000} commit: Greet the user\n", valueBefore: map[string]string{"1700000099 +0000": "e6e7\n"}, want: Lost{}},
		{name: "when ParseCreation with an oldest entry whose time is not a number then returns the parse error", reflog: "refs/heads/add-greeting@{now +0000} e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{now +0000} branch: Created from HEAD\n", wantErr: errors.New("the reflog entry \"refs/heads/add-greeting@{now +0000} e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{now +0000} branch: Created from HEAD\" has no time: strconv.ParseInt: parsing \"now\": invalid syntax")},
		{name: "when ParseCreation with a value before the oldest entry that cannot be read then returns the read error", reflog: "refs/heads/add-greeting@{1700000000 +0000} e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD\n", readErr: errors.New("exit status 128"), wantErr: errors.New("cannot read the value before the reflog entry \"refs/heads/add-greeting@{1700000000 +0000} e6e7 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD\": exit status 128")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCreation(tt.reflog, func(at string) (string, error) {
				return tt.valueBefore[at], tt.readErr
			})

			if got != tt.want || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
