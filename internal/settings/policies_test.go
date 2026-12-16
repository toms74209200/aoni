//go:build medium

package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestReadPolicies(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		dirs    []string
		want    []change.PolicyFile
		wantErr bool
	}{
		{name: "when ReadPolicies with two policies then returns them named by file in name order", files: map[string]string{".shampoo/policies/tests.toml": "text = \"t\"\n", ".shampoo/policies/errors.toml": "text = \"e\"\n"}, dirs: []string{".shampoo/policies"}, want: []change.PolicyFile{{Name: "errors", Content: []byte("text = \"e\"\n")}, {Name: "tests", Content: []byte("text = \"t\"\n")}}, wantErr: false},
		{name: "when ReadPolicies with files that are not TOML then returns the TOML ones alone", files: map[string]string{".shampoo/policies/tests.toml": "text = \"t\"\n", ".shampoo/policies/README.md": "# r\n", ".shampoo/policies/tests.toml.bak": "x"}, dirs: []string{".shampoo/policies"}, want: []change.PolicyFile{{Name: "tests", Content: []byte("text = \"t\"\n")}}, wantErr: false},
		{name: "when ReadPolicies with no policies directory then returns no policies", files: map[string]string{".shampoo/settings.toml": ""}, dirs: []string{".shampoo"}, want: []change.PolicyFile{}, wantErr: false},
		{name: "when ReadPolicies with a directory named like a policy then returns an error", files: map[string]string{}, dirs: []string{".shampoo/policies/tests.toml"}, want: nil, wantErr: true},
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

			got, err := ReadPolicies(root)

			if (err != nil) != tt.wantErr {
				t.Errorf("ReadPolicies() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReadPolicies() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
