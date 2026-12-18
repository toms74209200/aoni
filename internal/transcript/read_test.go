//go:build medium

package transcript

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRead(t *testing.T) {
	tests := []struct {
		name    string
		arrange func(dir string) error
		path    string
		want    map[string]string
		wantErr bool
	}{
		{name: "when Read with a transcript then returns its content", arrange: func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "t.jsonl"), []byte("{}\n"), 0o644)
		}, path: "t.jsonl", want: map[string]string{"t.jsonl": "{}\n"}, wantErr: false},
		{name: "when Read with a transcript that does not exist then returns it empty", arrange: func(dir string) error {
			return nil
		}, path: "t.jsonl", want: map[string]string{"t.jsonl": ""}, wantErr: false},
		{name: "when Read with a directory in the place of the transcript then returns an error", arrange: func(dir string) error {
			return os.Mkdir(filepath.Join(dir, "t.jsonl"), 0o755)
		}, path: "t.jsonl", want: map[string]string{}, wantErr: true},
		{name: "when Read with a subagent transcript then returns its content with the transcript", arrange: func(dir string) error {
			if err := os.MkdirAll(filepath.Join(dir, "t", "subagents"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "t", "subagents", "agent-1.jsonl"), []byte("{\"a\":1}\n"), 0o644)
		}, path: "t.jsonl", want: map[string]string{"t.jsonl": "", "t/subagents/agent-1.jsonl": "{\"a\":1}\n"}, wantErr: false},
		{name: "when Read with files in the subagents directory not named as JSON Lines or under a directory then returns the transcript alone", arrange: func(dir string) error {
			if err := os.MkdirAll(filepath.Join(dir, "t", "subagents", "nested"), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, "t", "subagents", "nested", "agent-1.jsonl"), []byte("{}\n"), 0o644); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "t", "subagents", "agent-2.json"), []byte("{}\n"), 0o644)
		}, path: "t.jsonl", want: map[string]string{"t.jsonl": ""}, wantErr: false},
		{name: "when Read with subagent transcripts among other files then returns the content of those named as JSON Lines with the transcript", arrange: func(dir string) error {
			if err := os.MkdirAll(filepath.Join(dir, "t", "subagents"), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, "t", "subagents", "agent-1.jsonl"), []byte("{\"a\":1}\n"), 0o644); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, "t", "subagents", "agent-2.txt"), []byte("{}\n"), 0o644); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "t", "subagents", "agent-3.jsonl"), []byte("{\"a\":3}\n"), 0o644)
		}, path: "t.jsonl", want: map[string]string{"t.jsonl": "", "t/subagents/agent-1.jsonl": "{\"a\":1}\n", "t/subagents/agent-3.jsonl": "{\"a\":3}\n"}, wantErr: false},
		{name: "when Read with a directory in the place of a subagent transcript then returns an error", arrange: func(dir string) error {
			return os.MkdirAll(filepath.Join(dir, "t", "subagents", "agent-1.jsonl"), 0o755)
		}, path: "t.jsonl", want: map[string]string{}, wantErr: true},
		{name: "when Read with a file in the place of the subagents directory then returns an error", arrange: func(dir string) error {
			if err := os.Mkdir(filepath.Join(dir, "t"), 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "t", "subagents"), []byte("{}\n"), 0o644)
		}, path: "t.jsonl", want: map[string]string{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := tt.arrange(dir); err != nil {
				t.Fatalf("arrange: %v", err)
			}

			t.Chdir(dir)

			read, err := Read(tt.path)

			got := map[string]string{}
			for path, content := range read {
				got[path] = string(content)
			}
			if !reflect.DeepEqual(got, tt.want) || (err != nil) != tt.wantErr {
				t.Errorf("Read() = %q, %v, want %q, error %v", got, err, tt.want, fmt.Sprint(tt.wantErr))
			}
		})
	}
}
