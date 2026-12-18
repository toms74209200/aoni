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
		want    []byte
		wantErr bool
	}{
		{name: "when Read with a transcript then returns its content", arrange: func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "t.jsonl"), []byte("{}\n"), 0o644)
		}, path: "t.jsonl", want: []byte("{}\n"), wantErr: false},
		{name: "when Read with a transcript that does not exist then returns it empty", arrange: func(dir string) error {
			return nil
		}, path: "t.jsonl", want: nil, wantErr: false},
		{name: "when Read with a directory in the place of the transcript then returns an error", arrange: func(dir string) error {
			return os.Mkdir(filepath.Join(dir, "t.jsonl"), 0o755)
		}, path: "t.jsonl", want: []byte{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := tt.arrange(dir); err != nil {
				t.Fatalf("arrange: %v", err)
			}

			got, err := Read(filepath.Join(dir, tt.path))

			if !reflect.DeepEqual(got, tt.want) || (err != nil) != tt.wantErr {
				t.Errorf("Read() = %q, %v, want %q, error %v", got, err, tt.want, fmt.Sprint(tt.wantErr))
			}
		})
	}
}
