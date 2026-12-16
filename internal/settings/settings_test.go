//go:build medium

package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRead(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		dirs    []string
		want    []byte
		wantErr bool
	}{
		{name: "when Read with a settings file then returns its content", files: map[string]string{".shampoo/settings.toml": "[review]\nmax_rounds = 3\n"}, dirs: []string{".shampoo"}, want: []byte("[review]\nmax_rounds = 3\n"), wantErr: false},
		{name: "when Read with an empty settings file then returns empty content", files: map[string]string{".shampoo/settings.toml": ""}, dirs: []string{".shampoo"}, want: []byte{}, wantErr: false},
		{name: "when Read with a .shampoo directory without settings then returns no content and no error", files: map[string]string{".shampoo/policies/tests.toml": "x"}, dirs: []string{".shampoo/policies"}, want: nil, wantErr: false},
		{name: "when Read with no .shampoo directory then returns no content and no error", files: map[string]string{}, dirs: []string{}, want: nil, wantErr: false},
		{name: "when Read with a directory in the place of the settings then returns an error", files: map[string]string{}, dirs: []string{".shampoo/settings.toml"}, want: nil, wantErr: true},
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
			if string(got) != string(tt.want) {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}
