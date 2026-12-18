//go:build medium

package ledger

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestOpenOffsets(t *testing.T) {
	tests := []struct {
		name string
		act  func(o Offsets, gitDir string) any
		want any
	}{
		{name: "when OpenOffsets with no offsets kept then returns absent", act: func(o Offsets, gitDir string) any {
			return o.Read()
		}, want: change.Absent{}},
		{name: "when OpenOffsets with offsets moved then returns them read back as one JSON line", act: func(o Offsets, gitDir string) any {
			return []any{o.Move(change.Offsets{"/t.jsonl": 3}), o.Read()}
		}, want: []any{nil, change.Present{Content: []byte(`{"/t.jsonl":3}` + "\n")}}},
		{name: "when OpenOffsets with offsets moved twice then returns the latest", act: func(o Offsets, gitDir string) any {
			return []any{o.Move(change.Offsets{"/t.jsonl": 3}), o.Move(change.Offsets{"/t.jsonl": 9}), o.Read()}
		}, want: []any{nil, nil, change.Present{Content: []byte(`{"/t.jsonl":9}` + "\n")}}},
		{name: "when OpenOffsets with offsets that cannot be read then returns unreadable", act: func(o Offsets, gitDir string) any {
			if err := os.MkdirAll(filepath.Join(gitDir, "aoni", "transcripts.json"), 0o755); err != nil {
				return err
			}
			return reflect.TypeOf(o.Read())
		}, want: reflect.TypeOf(change.Unreadable{})},
		{name: "when OpenOffsets with a place for them that cannot be written then returns an error", act: func(o Offsets, gitDir string) any {
			if err := os.WriteFile(filepath.Join(gitDir, "aoni"), nil, 0o644); err != nil {
				return err
			}
			return o.Move(change.Offsets{}) != nil
		}, want: true},
		{name: "when OpenOffsets with a directory in the place of the offsets then returns an error leaving no temporary file", act: func(o Offsets, gitDir string) any {
			if err := os.MkdirAll(filepath.Join(gitDir, "aoni", "transcripts.json", "inside"), 0o755); err != nil {
				return err
			}
			moved := o.Move(change.Offsets{})
			entries, err := os.ReadDir(filepath.Join(gitDir, "aoni"))
			return []any{moved != nil, len(entries), err}
		}, want: []any{true, 1, nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gitDir := t.TempDir()
			o := OpenOffsets(gitDir)

			got := tt.act(o, gitDir)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("OpenOffsets() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
