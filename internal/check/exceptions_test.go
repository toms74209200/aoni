//go:build medium

package check

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestClearExceptions(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		written  map[string]string
		wantErr  bool
		wantGone bool
	}{
		{name: "when ClearExceptions with a file left from before then returns no error with the file removed", file: "out/exceptions/lint.txt", written: map[string]string{"out/exceptions/lint.txt": "exception\n"}, wantErr: false, wantGone: true},
		{name: "when ClearExceptions with no file then returns no error", file: "out/exceptions/lint.txt", written: map[string]string{}, wantErr: false, wantGone: true},
		{name: "when ClearExceptions with a directory of files in its place then returns an error with the directory kept", file: "out", written: map[string]string{"out/exceptions/lint.txt": "exception\n"}, wantErr: true, wantGone: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for path, content := range tt.written {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), os.ModePerm); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, path), []byte(content), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}

			err := ClearExceptions(root, change.ExceptionsFile{File: tt.file})

			_, statErr := os.Stat(filepath.Join(root, tt.file))
			if (err != nil) != tt.wantErr || errors.Is(statErr, fs.ErrNotExist) != tt.wantGone {
				t.Errorf("got %v, file left %v, want error %v, removed %v", err, statErr, tt.wantErr, tt.wantGone)
			}
		})
	}
}

func TestReadExceptions(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		written map[string]string
		want    change.LedgerRead
	}{
		{name: "when ReadExceptions with a file the check wrote then returns its content", file: "out/exceptions/lint.txt", written: map[string]string{"out/exceptions/lint.txt": "a\nb\n"}, want: change.Present{Content: []byte("a\nb\n")}},
		{name: "when ReadExceptions with an empty file then returns it empty", file: "lint.txt", written: map[string]string{"lint.txt": ""}, want: change.Present{Content: []byte{}}},
		{name: "when ReadExceptions with no file then returns Absent", file: "out/exceptions/lint.txt", written: map[string]string{}, want: change.Absent{}},
		{name: "when ReadExceptions with a directory in place of the file then returns Unreadable", file: "out", written: map[string]string{"out/exceptions/lint.txt": "a\n"}, want: change.Unreadable{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for path, content := range tt.written {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), os.ModePerm); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, path), []byte(content), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}

			got := ReadExceptions(root, change.ExceptionsFile{File: tt.file})

			unreadable, isUnreadable := got.(change.Unreadable)
			if isUnreadable {
				got = change.Unreadable{}
			}
			if !reflect.DeepEqual(got, tt.want) || isUnreadable && unreadable.Err == nil {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
