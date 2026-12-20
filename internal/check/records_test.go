//go:build medium

package check

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRunOnRecords(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		content  string
		dir      string
		command  change.Command
		records  change.Records
		wantCode int
		want     string
		wantErr  bool
	}{
		{name: "when RunOnRecords with a command reading the records then returns them as its output", file: "a.txt", content: "content of a\n", dir: "", command: "cat <records>", records: change.Records("{\"change\":\"a\"}\n{\"change\":\"b\"}\n"), wantCode: 0, want: "{\"change\":\"a\"}\n{\"change\":\"b\"}\n", wantErr: false},
		{name: "when RunOnRecords with a command naming the records twice then returns both read", file: "a.txt", content: "content of a\n", dir: "", command: "cat <records> <records>", records: change.Records("{\"change\":\"a\"}\n"), wantCode: 0, want: "{\"change\":\"a\"}\n{\"change\":\"a\"}\n", wantErr: false},
		{name: "when RunOnRecords with a command that exits 1 then returns code 1 and its output with no error", file: "a.txt", content: "content of a\n", dir: "", command: "wc -l < <records>; exit 1", records: change.Records("{\"change\":\"a\"}\n{\"change\":\"b\"}\n"), wantCode: 1, want: "2\n", wantErr: false},
		{name: "when RunOnRecords with a command in the root then returns what it reads there", file: "a.txt", content: "content of a\n", dir: "", command: "cat a.txt", records: change.Records(""), wantCode: 0, want: "content of a\n", wantErr: false},
		{name: "when RunOnRecords with a root that does not exist then returns an error", file: "a.txt", content: "content of a\n", dir: "missing", command: "cat <records>", records: change.Records(""), wantCode: 0, want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, tt.file), []byte(tt.content), os.ModePerm); err != nil {
				t.Fatal(err)
			}

			got, err := RunOnRecords(filepath.Join(root, tt.dir), tt.command, tt.records)

			if (err != nil) != tt.wantErr || got.Code != tt.wantCode || string(got.Output) != tt.want {
				t.Errorf("got %d, %q, %v, want %d, %q, error %v", got.Code, got.Output, err, tt.wantCode, tt.want, tt.wantErr)
			}
		})
	}
}

func TestRunOnRecordsRemoval(t *testing.T) {
	tests := []struct {
		name     string
		command  change.Command
		records  change.Records
		wantCode int
	}{
		{name: "when RunOnRecords with a command printing the path of the records then returns a path removed after the run", command: "printf %s <records>", records: change.Records("{\"change\":\"a\"}\n"), wantCode: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RunOnRecords(t.TempDir(), tt.command, tt.records)

			_, statErr := os.Stat(strings.TrimSpace(string(got.Output)))
			if err != nil || got.Code != tt.wantCode || !errors.Is(statErr, fs.ErrNotExist) {
				t.Errorf("got %d, %q, %v, stat %v, want %d, a removed path, <nil>", got.Code, got.Output, err, statErr, tt.wantCode)
			}
		})
	}
}

func TestRunOnRecordsTemporaryDirectory(t *testing.T) {
	tests := []struct {
		name     string
		variable string
		dir      string
		command  change.Command
		records  change.Records
		wantCode int
		want     string
	}{
		{name: "when RunOnRecords with a temporary directory holding a space then returns the records read", variable: "TMPDIR", dir: "with space", command: "cat <records>", records: change.Records("{\"change\":\"a\"}\n"), wantCode: 0, want: "{\"change\":\"a\"}\n"},
		{name: "when RunOnRecords with a temporary directory holding shell metacharacters then returns the records read", variable: "TMPDIR", dir: "it's $(echo x);`echo y`", command: "cat <records>", records: change.Records("{\"change\":\"a\"}\n"), wantCode: 0, want: "{\"change\":\"a\"}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			temporary := filepath.Join(t.TempDir(), tt.dir)
			if err := os.Mkdir(temporary, os.ModePerm); err != nil {
				t.Fatal(err)
			}
			t.Setenv(tt.variable, temporary)

			got, err := RunOnRecords(t.TempDir(), tt.command, tt.records)

			if err != nil || got.Code != tt.wantCode || string(got.Output) != tt.want {
				t.Errorf("got %d, %q, %v, want %d, %q, <nil>", got.Code, got.Output, err, tt.wantCode, tt.want)
			}
		})
	}
}
