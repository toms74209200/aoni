//go:build medium

package workflow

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
		want    []change.WorkflowFile
		wantErr bool
	}{
		{name: "when Read with two workflows then returns them by their path from the root in name order", files: map[string]string{".github/workflows/test.yml": "name: test\n", ".github/workflows/lint.yml": "name: lint\n"}, dirs: []string{".github/workflows"}, want: []change.WorkflowFile{{Path: ".github/workflows/lint.yml", Content: []byte("name: lint\n")}, {Path: ".github/workflows/test.yml", Content: []byte("name: test\n")}}, wantErr: false},
		{name: "when Read with workflows of both extensions then returns the yml ones before the yaml ones", files: map[string]string{".github/workflows/a.yaml": "name: a\n", ".github/workflows/b.yml": "name: b\n"}, dirs: []string{".github/workflows"}, want: []change.WorkflowFile{{Path: ".github/workflows/b.yml", Content: []byte("name: b\n")}, {Path: ".github/workflows/a.yaml", Content: []byte("name: a\n")}}, wantErr: false},
		{name: "when Read with files that are not YAML then returns the YAML ones alone", files: map[string]string{".github/workflows/ci.yml": "name: ci\n", ".github/workflows/README.md": "# r\n", ".github/workflows/ci.yml.bak": "x"}, dirs: []string{".github/workflows"}, want: []change.WorkflowFile{{Path: ".github/workflows/ci.yml", Content: []byte("name: ci\n")}}, wantErr: false},
		{name: "when Read with workflows under another directory then returns no workflows", files: map[string]string{".github/ci.yml": "name: ci\n"}, dirs: []string{".github"}, want: []change.WorkflowFile{}, wantErr: false},
		{name: "when Read with no workflows directory then returns no workflows", files: map[string]string{"a.txt": ""}, dirs: []string{}, want: []change.WorkflowFile{}, wantErr: false},
		{name: "when Read with a file where the workflows directory goes then returns an error", files: map[string]string{".github/workflows": ""}, dirs: []string{".github"}, want: nil, wantErr: true},
		{name: "when Read with a directory named like a workflow then returns an error", files: map[string]string{}, dirs: []string{".github/workflows/ci.yml"}, want: nil, wantErr: true},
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
