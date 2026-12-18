//go:build small

package change

import (
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"
)

func TestSubagentTranscripts(t *testing.T) {
	tests := []struct {
		name   string
		dir    string
		listed func() ([]fs.DirEntry, error)
		want   []string
	}{
		{name: "when SubagentTranscripts with no entries then returns none", dir: "/t/subagents", listed: func() ([]fs.DirEntry, error) {
			return fs.ReadDir(fstest.MapFS{}, ".")
		}, want: []string{}},
		{name: "when SubagentTranscripts with a file named as JSON Lines then returns its path", dir: "/t/subagents", listed: func() ([]fs.DirEntry, error) {
			return fs.ReadDir(fstest.MapFS{"agent-1.jsonl": {}}, ".")
		}, want: []string{"/t/subagents/agent-1.jsonl"}},
		{name: "when SubagentTranscripts with a file not named as JSON Lines then returns none", dir: "/t/subagents", listed: func() ([]fs.DirEntry, error) {
			return fs.ReadDir(fstest.MapFS{"agent-1.json": {}}, ".")
		}, want: []string{}},
		{name: "when SubagentTranscripts with a directory named as JSON Lines then returns its path", dir: "/t/subagents", listed: func() ([]fs.DirEntry, error) {
			return fs.ReadDir(fstest.MapFS{"agent-1.jsonl": {Mode: fs.ModeDir}}, ".")
		}, want: []string{"/t/subagents/agent-1.jsonl"}},
		{name: "when SubagentTranscripts with a directory holding a file named as JSON Lines then returns none", dir: "/t/subagents", listed: func() ([]fs.DirEntry, error) {
			return fs.ReadDir(fstest.MapFS{"nested/agent-1.jsonl": {}}, ".")
		}, want: []string{}},
		{name: "when SubagentTranscripts with files named and not named as JSON Lines then returns the paths of those named so", dir: "/t/subagents", listed: func() ([]fs.DirEntry, error) {
			return fs.ReadDir(fstest.MapFS{"agent-1.jsonl": {}, "agent-2.txt": {}, "agent-3.jsonl": {}}, ".")
		}, want: []string{"/t/subagents/agent-1.jsonl", "/t/subagents/agent-3.jsonl"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listed, err := tt.listed()
			if err != nil {
				t.Fatalf("arrange: %v", err)
			}

			got := SubagentTranscripts(tt.dir, listed)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SubagentTranscripts() = %v, want %v", got, tt.want)
			}
		})
	}
}
