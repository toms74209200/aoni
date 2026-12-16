//go:build medium

package screen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		script   string
		command  change.Command
		port     change.Port
		comment  change.ScreenComment
		recorded string
		want     string
		wantRun  bool
		wantErr  bool
	}{
		{name: "when Add with a comment on one new line then returns no error and gives the command the port and the comment as JSON", file: "difit", script: "#!/bin/sh\nprintf '%s\\n' \"$@\" > args\nprintf 'added\\n'\n", command: "./difit", port: 4966, comment: change.ScreenComment{Type: "thread", FilePath: "a.txt", Position: change.ScreenPosition{Side: change.NewSide{}, Start: 1, End: 1}, Body: "b", Author: "aoni"}, recorded: "args", want: "comment\nadd\n--port\n4966\n" + `{"type":"thread","filePath":"a.txt","position":{"side":"new","line":1},"body":"b","author":"aoni"}` + "\n", wantRun: true, wantErr: false},
		{name: "when Add with a comment on old lines then returns no error and gives the command their range", file: "difit", script: "#!/bin/sh\nprintf '%s\\n' \"$@\" > args\n", command: "./difit", port: 5000, comment: change.ScreenComment{Type: "thread", FilePath: "b.txt", Position: change.ScreenPosition{Side: change.OldSide{}, Start: 2, End: 4}, Body: "b", Author: "aoni"}, recorded: "args", want: "comment\nadd\n--port\n5000\n" + `{"type":"thread","filePath":"b.txt","position":{"side":"old","line":{"start":2,"end":4}},"body":"b","author":"aoni"}` + "\n", wantRun: true, wantErr: false},
		{name: "when Add with a command that fails then returns an error", file: "difit", script: "#!/bin/sh\nprintf '%s\\n' \"$@\" > args\nexit 1\n", command: "./difit", port: 4966, comment: change.ScreenComment{Type: "thread", FilePath: "a.txt", Position: change.ScreenPosition{Side: change.NewSide{}, Start: 1, End: 1}, Body: "b", Author: "aoni"}, recorded: "args", want: "comment\nadd\n--port\n4966\n" + `{"type":"thread","filePath":"a.txt","position":{"side":"new","line":1},"body":"b","author":"aoni"}` + "\n", wantRun: true, wantErr: true},
		{name: "when Add with a comment on no side then returns an error without running the command", file: "difit", script: "#!/bin/sh\nprintf '%s\\n' \"$@\" > args\n", command: "./difit", port: 4966, comment: change.ScreenComment{Type: "thread", FilePath: "a.txt", Position: change.ScreenPosition{Side: nil, Start: 1, End: 1}, Body: "b", Author: "aoni"}, recorded: "args", want: "", wantRun: false, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, tt.file), []byte(tt.script), os.ModePerm); err != nil {
				t.Fatal(err)
			}

			err := Add(root, tt.command, tt.port, tt.comment)

			got, readErr := os.ReadFile(filepath.Join(root, tt.recorded))
			if (readErr == nil) != tt.wantRun {
				t.Errorf("Add() ran the command: %v, want %v", readErr == nil, tt.wantRun)
			}
			if (err != nil) != tt.wantErr {
				t.Errorf("Add() error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(got) != tt.want {
				t.Errorf("Add() gave the command %q, want %q", got, tt.want)
			}
		})
	}
}
