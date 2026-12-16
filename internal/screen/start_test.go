//go:build medium

package screen

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/toms74209200/aoni/internal/change"
)

func TestStart(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		script   string
		command  change.Command
		commits  change.Commits
		comments []change.PacedComment
		want     string
		wantErr  bool
	}{
		{name: "when Start with no comments then returns the output of the command run with the commits and in the background", file: "difit", script: "#!/bin/sh\nprintf '%s\\n' \"$@\"\n", command: "./difit", commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "eceb8538af2589857f645b02ec876f526766795d"}, comments: nil, want: "eceb8538af2589857f645b02ec876f526766795d\nb6c99880a620c59591ea48e9ec11f30add1322bd\n--background\n", wantErr: false},
		{name: "when Start with comments then returns the output of the command given each comment as JSON with its UTC creation time", file: "difit", script: "#!/bin/sh\nprintf '%s\\n' \"$@\"\n", command: "./difit", commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "eceb8538af2589857f645b02ec876f526766795d"}, comments: []change.PacedComment{
			{ScreenComment: change.ScreenComment{Type: "thread", FilePath: "a.txt", Position: change.ScreenPosition{Side: change.NewSide{}, Start: 1, End: 1}, Body: "first", Author: "aoni"}, CreatedAt: time.Unix(1700000000, 0).In(time.FixedZone("JST", 9*60*60))},
			{ScreenComment: change.ScreenComment{Type: "thread", FilePath: "b.txt", Position: change.ScreenPosition{Side: change.OldSide{}, Start: 2, End: 3}, Body: "second", Author: "aoni"}, CreatedAt: time.Unix(1700000001, 5000000)},
		}, want: "eceb8538af2589857f645b02ec876f526766795d\nb6c99880a620c59591ea48e9ec11f30add1322bd\n--background\n--comment\n" + `{"type":"thread","filePath":"a.txt","position":{"side":"new","line":1},"body":"first","author":"aoni","createdAt":"2023-11-14T22:13:20.000Z"}` + "\n--comment\n" + `{"type":"thread","filePath":"b.txt","position":{"side":"old","line":{"start":2,"end":3}},"body":"second","author":"aoni","createdAt":"2023-11-14T22:13:21.005Z"}` + "\n", wantErr: false},
		{name: "when Start with a command that carries its own arguments then returns the output with them before the commits", file: "difit", script: "#!/bin/sh\nprintf '%s\\n' \"$@\"\n", command: "./difit --mode split", commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "eceb8538af2589857f645b02ec876f526766795d"}, comments: nil, want: "--mode\nsplit\neceb8538af2589857f645b02ec876f526766795d\nb6c99880a620c59591ea48e9ec11f30add1322bd\n--background\n", wantErr: false},
		{name: "when Start with a command run in the root then returns the output of a script found by a relative path", file: "difit", script: "#!/bin/sh\nprintf 'http://localhost:4966\\n'\n", command: "./difit", commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "eceb8538af2589857f645b02ec876f526766795d"}, comments: nil, want: "http://localhost:4966\n", wantErr: false},
		{name: "when Start with a command that fails then returns an error", file: "difit", script: "#!/bin/sh\nprintf 'partial\\n'\nexit 1\n", command: "./difit", commits: change.Commits{From: "b6c99880a620c59591ea48e9ec11f30add1322bd", To: "eceb8538af2589857f645b02ec876f526766795d"}, comments: nil, want: "partial\n", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, tt.file), []byte(tt.script), os.ModePerm); err != nil {
				t.Fatal(err)
			}

			got, err := Start(root, tt.command, tt.commits, tt.comments)

			if (err != nil) != tt.wantErr {
				t.Errorf("Start() error = %v, wantErr %v", err, tt.wantErr)
			}
			if string(got) != tt.want {
				t.Errorf("Start() = %q, want %q", got, tt.want)
			}
		})
	}
}
