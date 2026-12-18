//go:build medium

package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestWritePolicy(t *testing.T) {
	tests := []struct {
		name        string
		files       map[string]string
		policy      change.PolicyFile
		want        change.PolicyWriting
		wantFile    string
		wantContent string
	}{
		{name: "when WritePolicy with no .shampoo then returns it written with the policy in its file", files: map[string]string{}, policy: change.PolicyFile{Name: "tests", Content: []byte("review = true\ntext = \"t\"\n")}, want: change.PolicyWritten{Path: ".shampoo/policies/tests.toml"}, wantFile: ".shampoo/policies/tests.toml", wantContent: "review = true\ntext = \"t\"\n"},
		{name: "when WritePolicy with other policies then returns it written with the policy in its file beside them", files: map[string]string{".shampoo/policies/errors.toml": "text = \"e\"\n"}, policy: change.PolicyFile{Name: "tests", Content: []byte("text = \"t\"\n")}, want: change.PolicyWritten{Path: ".shampoo/policies/tests.toml"}, wantFile: ".shampoo/policies/tests.toml", wantContent: "text = \"t\"\n"},
		{name: "when WritePolicy with the policy already there then returns it kept with the file as it was", files: map[string]string{".shampoo/policies/tests.toml": "text = 'by hand'\n"}, policy: change.PolicyFile{Name: "tests", Content: []byte("text = \"t\"\n")}, want: change.PolicyKept{Path: ".shampoo/policies/tests.toml"}, wantFile: ".shampoo/policies/tests.toml", wantContent: "text = 'by hand'\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for path, content := range tt.files {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), os.ModePerm); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, path), []byte(content), os.ModePerm); err != nil {
					t.Fatal(err)
				}
			}

			got := WritePolicy(root, tt.policy)

			content, err := os.ReadFile(filepath.Join(root, tt.wantFile))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) || string(content) != tt.wantContent {
				t.Errorf("WritePolicy() = %#v, content %q, want %#v, content %q", got, content, tt.want, tt.wantContent)
			}
		})
	}
}
