//go:build medium

package check

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestReadRules(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		dirs    []string
		want    []change.RuleFile
		wantErr bool
	}{
		{name: "when ReadRules with two rules then returns them named by file in name order", files: map[string]string{".shampoo/rules/no-todo.toml": "pattern = \"TODO\"\n", ".shampoo/rules/no-fmt.toml": "pattern = \"fmt.Print\"\n"}, dirs: []string{".shampoo/rules"}, want: []change.RuleFile{{Name: "no-fmt", Content: []byte("pattern = \"fmt.Print\"\n")}, {Name: "no-todo", Content: []byte("pattern = \"TODO\"\n")}}, wantErr: false},
		{name: "when ReadRules with files that are not TOML then returns the TOML ones alone", files: map[string]string{".shampoo/rules/no-todo.toml": "pattern = \"TODO\"\n", ".shampoo/rules/README.md": "# r\n", ".shampoo/rules/no-todo.toml.bak": "x"}, dirs: []string{".shampoo/rules"}, want: []change.RuleFile{{Name: "no-todo", Content: []byte("pattern = \"TODO\"\n")}}, wantErr: false},
		{name: "when ReadRules with rules under another directory then returns no rules", files: map[string]string{".shampoo/checks/no-todo.toml": "pattern = \"TODO\"\n"}, dirs: []string{".shampoo/checks"}, want: []change.RuleFile{}, wantErr: false},
		{name: "when ReadRules with no rules directory then returns no rules", files: map[string]string{".shampoo/settings.toml": ""}, dirs: []string{".shampoo"}, want: []change.RuleFile{}, wantErr: false},
		{name: "when ReadRules with a file where the rules directory goes then returns an error", files: map[string]string{".shampoo/rules": ""}, dirs: []string{".shampoo"}, want: nil, wantErr: true},
		{name: "when ReadRules with a directory named like a rule then returns an error", files: map[string]string{}, dirs: []string{".shampoo/rules/no-todo.toml"}, want: nil, wantErr: true},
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

			got, err := ReadRules(root)

			if (err != nil) != tt.wantErr {
				t.Errorf("ReadRules() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReadRules() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
