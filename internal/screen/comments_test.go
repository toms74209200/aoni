//go:build medium

package screen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestComments(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		script  string
		command change.Command
		port    change.Port
		want    string
		wantErr bool
	}{
		{name: "when Comments with a port then returns the output of the command asked for the comments of that port as JSON", file: "difit", script: "#!/bin/sh\nprintf '%s\\n' \"$@\"\n", command: "./difit", port: 4966, want: "comment\nget\n--port\n4966\n--format\njson\n", wantErr: false},
		{name: "when Comments with a command that prints comments then returns them as they are", file: "difit", script: "#!/bin/sh\nprintf '[{\"id\":\"c1\",\"body\":\"b\"}]'\n", command: "./difit", port: 4966, want: `[{"id":"c1","body":"b"}]`, wantErr: false},
		{name: "when Comments with a command that fails then returns an error", file: "difit", script: "#!/bin/sh\nexit 3\n", command: "./difit", port: 4966, want: "", wantErr: true},
		{name: "when Comments with a command that does not exist then returns an error", file: "difit", script: "", command: "./missing", port: 4966, want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, tt.file), []byte(tt.script), os.ModePerm); err != nil {
				t.Fatal(err)
			}

			got, err := Comments(root, tt.command, tt.port)

			if (err != nil) != tt.wantErr {
				t.Errorf("Comments() error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(got) != tt.want {
				t.Errorf("Comments() = %q, want %q", got, tt.want)
			}
		})
	}
}
