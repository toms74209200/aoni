//go:build small

package change

import (
	"crypto/sha256"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParseFiles(t *testing.T) {
	tests := []struct {
		name  string
		shown io.Reader
		most  int
		want  []string
	}{
		{name: "when ParseFiles with commits and trees and files then returns the files alone", shown: strings.NewReader("commit c100000000000000000000000000000000000000 1\nx\ntree t1 1\nx\nblob b1 4\na\nb\n\nblob b2 0\n\n"), most: 9, want: []string{"a\nb\n", ""}},
		{name: "when ParseFiles with an object git does not have then returns an error after the files before it", shown: strings.NewReader("blob b1 1\na\nb2 missing\nblob b3 1\nb\n"), most: 9, want: []string{"a", "git does not have an object of the telemetry"}},
		{name: "when ParseFiles with objects that cannot be read on then returns the error after the files before it", shown: io.MultiReader(strings.NewReader("blob b1 1\na\n"), iotest.ErrReader(errors.New("exit status 128"))), most: 9, want: []string{"a", `git told an object no further than "": exit status 128`}},
		{name: "when ParseFiles with a taker of the first file alone then returns it", shown: strings.NewReader("blob b1 1\na\nblob b2 1\nb\n"), most: 1, want: []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []string{}
			for file, err := range ParseFiles(tt.shown) {
				if err != nil {
					got = append(got, err.Error())
					continue
				}
				content, err := io.ReadAll(file.Content)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, string(content))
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

func TestParseSharedLines(t *testing.T) {
	tests := []struct {
		name  string
		shown io.Reader
		most  int
		want  []any
	}{
		{name: "when ParseSharedLines with files then returns every line of each whether or not a line break ends it", shown: strings.NewReader("blob b1 3\na\nb\nblob b2 4\nb\n\r\n\n"), most: 9, want: []any{SharedLine(sha256.Sum256([]byte("a"))), SharedLine(sha256.Sum256([]byte("b"))), SharedLine(sha256.Sum256([]byte("b"))), SharedLine(sha256.Sum256([]byte("\r")))}},
		{name: "when ParseSharedLines with an object git does not have then returns an error", shown: strings.NewReader("b1 missing\nblob b2 1\na\n"), most: 9, want: []any{"git does not have an object of the telemetry"}},
		{name: "when ParseSharedLines with a file that cannot be read on then returns the error once", shown: io.MultiReader(strings.NewReader("blob b1 9\na\n"), iotest.ErrReader(errors.New("exit status 128"))), most: 9, want: []any{SharedLine(sha256.Sum256([]byte("a"))), "exit status 128"}},
		{name: "when ParseSharedLines with a taker of the first line alone then returns it", shown: strings.NewReader("blob b1 3\na\nb\n"), most: 1, want: []any{SharedLine(sha256.Sum256([]byte("a")))}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []any{}
			for line, err := range ParseSharedLines(tt.shown) {
				if err != nil {
					got = append(got, err.Error())
					continue
				}
				got = append(got, line)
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
