//go:build medium

package check

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestRead(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		dirs    []string
		want    []change.CheckFile
		wantErr bool
	}{
		{name: "when Read with two checks then returns them named by file in name order", files: map[string]string{".shampoo/checks/test.toml": "command = \"make test\"\n", ".shampoo/checks/lint.toml": "command = \"make lint\"\n"}, dirs: []string{".shampoo/checks"}, want: []change.CheckFile{{Name: "lint", Content: []byte("command = \"make lint\"\n")}, {Name: "test", Content: []byte("command = \"make test\"\n")}}, wantErr: false},
		{name: "when Read with files that are not TOML then returns the TOML ones alone", files: map[string]string{".shampoo/checks/lint.toml": "command = \"make lint\"\n", ".shampoo/checks/README.md": "# r\n", ".shampoo/checks/lint.toml.bak": "x"}, dirs: []string{".shampoo/checks"}, want: []change.CheckFile{{Name: "lint", Content: []byte("command = \"make lint\"\n")}}, wantErr: false},
		{name: "when Read with checks under another directory then returns no checks", files: map[string]string{".shampoo/rules/lint.toml": "command = \"make lint\"\n"}, dirs: []string{".shampoo/rules"}, want: []change.CheckFile{}, wantErr: false},
		{name: "when Read with no checks directory then returns no checks", files: map[string]string{".shampoo/settings.toml": ""}, dirs: []string{".shampoo"}, want: []change.CheckFile{}, wantErr: false},
		{name: "when Read with a file where the checks directory goes then returns an error", files: map[string]string{".shampoo/checks": ""}, dirs: []string{".shampoo"}, want: nil, wantErr: true},
		{name: "when Read with a directory named like a check then returns an error", files: map[string]string{}, dirs: []string{".shampoo/checks/lint.toml"}, want: nil, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range tt.dirs {
				if err := os.MkdirAll(filepath.Join(root, dir), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}
			for path, content := range tt.files {
				if err := os.WriteFile(filepath.Join(root, path), []byte(content), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}

			got, err := Read(root)

			if (err != nil) != tt.wantErr {
				t.Errorf("Read() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Read() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
