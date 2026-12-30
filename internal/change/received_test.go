//go:build small

package change

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParseReceived(t *testing.T) {
	tests := []struct {
		name    string
		listed  string
		listErr error
		asked   string
		shown   io.Reader
		showErr error
		most    int
		want    []string
	}{
		{name: "when ParseReceived with no ref then returns nothing asking for no object", showErr: errors.New("no git"), most: 9, want: []string{}},
		{name: "when ParseReceived with refs that cannot be listed then returns the error alone", listed: "a commit c100000000000000000000000000000000000000\n", listErr: errors.New("exit status 128"), most: 9, want: []string{"exit status 128"}},
		{name: "when ParseReceived with a ref at a commit of no object id then returns the error asking for no object", listed: "a commit x1\n", most: 9, want: []string{`git told no commit of the ref a: "x1" is not a hex object id of 40 or 64 digits`}},
		{name: "when ParseReceived with objects that cannot be shown then returns the error after the refs at no commit", listed: "a blob x\nb commit c100000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\n", showErr: errors.New("no git"), most: 9, want: []string{"a it points at no commit\n", "no git"}},
		{name: "when ParseReceived with files of two commits then returns the record of every line", listed: "a commit c100000000000000000000000000000000000000\nb commit c200000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\nc200000000000000000000000000000000000000\n", shown: strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\ntree t1 1\nx\nblob b1 146\n{\"at\":\"1970-01-01T00:00:00.001Z\",\"seq\":1,\"record\":{\"id\":\"A\",\"type\":\"t\"}}\n{\"at\":\"1970-01-01T00:00:00.002Z\",\"seq\":2,\"record\":{\"id\":\"B\",\"type\":\"t\"}}\n\ncommit c200000000000000000000000000000000000000 1\nx\ntree t1 1\nx\nblob b1 72\n{\"at\":\"1970-01-01T00:00:00.003Z\",\"seq\":3,\"record\":{\"id\":\"C\",\"type\":\"t\"}}\n"), most: 9, want: []string{"1 1 A {\"id\":\"A\",\"type\":\"t\"}\n", "2 2 B {\"id\":\"B\",\"type\":\"t\"}\n", "3 3 C {\"id\":\"C\",\"type\":\"t\"}\n"}},
		{name: "when ParseReceived with lines that are no record then returns the others with each ref of their commit left out once", listed: "a commit c100000000000000000000000000000000000000\nb commit c200000000000000000000000000000000000000\nc commit c100000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\nc200000000000000000000000000000000000000\nc100000000000000000000000000000000000000\n", shown: strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\nblob b1 78\nx\n\n{\"at\":\"1970-01-01T00:00:00.001Z\",\"seq\":1,\"record\":{\"id\":\"A\",\"type\":\"t\"}}\nx\n\nblob b1 2\nx\n\ncommit c200000000000000000000000000000000000000 1\nx\nblob b1 2\ny\n\n"), most: 9, want: []string{
			"a a line in it is no record: jsontext: invalid character 'x' at start of value\n", "c a line in it is no record: jsontext: invalid character 'x' at start of value\n", "1 1 A {\"id\":\"A\",\"type\":\"t\"}\n",
			"b a line in it is no record: jsontext: invalid character 'y' at start of value\n",
		}},
		{name: "when ParseReceived with a line that is no record in the later of two commits then returns the ref of that one alone left out", listed: "a commit c100000000000000000000000000000000000000\nb commit c200000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\nc200000000000000000000000000000000000000\n", shown: strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\ncommit c200000000000000000000000000000000000000 1\nx\nblob b1 2\nx\n\n"), most: 9, want: []string{"b a line in it is no record: jsontext: invalid character 'x' at start of value\n"}},
		{name: "when ParseReceived with refs at no commit then returns each left out", listed: "a blob x\nb blob x\n", most: 9, want: []string{"a it points at no commit\n", "b it points at no commit\n"}},
		{name: "when ParseReceived with objects that cannot be read on then returns the error after the records before it", listed: "a commit c100000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\n", shown: io.MultiReader(strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\nblob b1 73\n{\"at\":\"1970-01-01T00:00:00.001Z\",\"seq\":1,\"record\":{\"id\":\"A\",\"type\":\"t\"}}\n\n"), iotest.ErrReader(errors.New("exit status 128"))), most: 9, want: []string{"1 1 A {\"id\":\"A\",\"type\":\"t\"}\n", `git told an object no further than "": exit status 128`}},
		{name: "when ParseReceived with a file that cannot be read on then returns the error after the records before it", listed: "a commit c100000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\n", shown: io.MultiReader(strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\nblob b1 99\n{\"at\":\"1970-01-01T00:00:00.001Z\",\"seq\":1,\"record\":{\"id\":\"A\",\"type\":\"t\"}}\nx"), iotest.ErrReader(errors.New("exit status 128"))), most: 9, want: []string{"1 1 A {\"id\":\"A\",\"type\":\"t\"}\n", `exit status 128`}},
		{name: "when ParseReceived with an object git does not have then returns an error after the records before it", listed: "a commit c100000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\n", shown: strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\nblob b1 73\n{\"at\":\"1970-01-01T00:00:00.001Z\",\"seq\":1,\"record\":{\"id\":\"A\",\"type\":\"t\"}}\n\nb9 missing\ncommit c100000000000000000000000000000000000000 1\nx\n"), most: 9, want: []string{"1 1 A {\"id\":\"A\",\"type\":\"t\"}\n", `git does not have an object of what was received`}},
		{name: "when ParseReceived with a taker of the first ref at no commit alone then returns it", listed: "a blob x\nb blob x\n", most: 1, want: []string{"a it points at no commit\n"}},
		{name: "when ParseReceived with a taker of the first record alone then returns it", listed: "a commit c100000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\n", shown: strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\nblob b1 75\n{\"at\":\"1970-01-01T00:00:00.001Z\",\"seq\":1,\"record\":{\"id\":\"A\",\"type\":\"t\"}}\nx\n\n"), most: 1, want: []string{"1 1 A {\"id\":\"A\",\"type\":\"t\"}\n"}},
		{name: "when ParseReceived with a taker of the first line left out alone then returns it", listed: "a commit c100000000000000000000000000000000000000\nb commit c100000000000000000000000000000000000000\n", asked: "c100000000000000000000000000000000000000\nc100000000000000000000000000000000000000\n", shown: strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\nblob b1 2\nx\n\n"), most: 1, want: []string{"a a line in it is no record: jsontext: invalid character 'x' at start of value\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []string{}
			for received, err := range ParseReceived(func() ([]byte, error) { return []byte(tt.listed), tt.listErr }, func(commits string) (io.Reader, error) {
				if commits != tt.asked {
					t.Errorf("asked for %q, want %q", commits, tt.asked)
				}
				return tt.shown, tt.showErr
			}) {
				if err != nil {
					got = append(got, err.Error())
					continue
				}
				switch r := received.(type) {
				case PlacedRecord:
					got = append(got, fmt.Sprintln(int64(r.At), r.Seq, r.ID, string(r.Record)))
				case LeftOut:
					got = append(got, fmt.Sprintln(r.Ref, r.Why))
				}
				if len(got) == tt.most {
					break
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
