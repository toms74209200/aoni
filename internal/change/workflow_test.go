//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseWorkflowEntries(t *testing.T) {
	tests := []struct {
		name  string
		names []string
		want  []WorkflowEntry
	}{
		{name: "when ParseWorkflowEntries with no names then returns no entries", names: nil, want: []WorkflowEntry{}},
		{name: "when ParseWorkflowEntries with yml names then returns them in their order", names: []string{"build.yml", "lint.yml"}, want: []WorkflowEntry{"build.yml", "lint.yml"}},
		{name: "when ParseWorkflowEntries with a yaml name before a yml name then returns the yml name first", names: []string{"audit.yaml", "build.yml"}, want: []WorkflowEntry{"build.yml", "audit.yaml"}},
		{name: "when ParseWorkflowEntries with names of other suffixes then returns no entries", names: []string{"README.md", "build.yml.bak", "build.YML", "yml"}, want: []WorkflowEntry{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseWorkflowEntries(tt.names)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseExpected(t *testing.T) {
	tests := []struct {
		name    string
		files   []WorkflowFile
		want    []string
		wantErr string
	}{
		{name: "when ParseExpected with no workflows then returns no workflow", files: nil, want: []string{}, wantErr: `<nil>`},
		{name: "when ParseExpected with an event of pull_request then returns the workflow", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\non: pull_request\n")}}, want: []string{"build"}, wantErr: `<nil>`},
		{name: "when ParseExpected with an event of push then returns no workflow", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non: push\n")}}, want: []string{}, wantErr: `<nil>`},
		{name: "when ParseExpected with a list of events naming pull_request then returns the workflow", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\non: [push, pull_request]\n")}}, want: []string{"build"}, wantErr: `<nil>`},
		{name: "when ParseExpected with a list of events leaving out pull_request then returns no workflow", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non: [push, workflow_dispatch]\n")}}, want: []string{}, wantErr: `<nil>`},
		{name: "when ParseExpected with a mapping of events keyed by pull_request then returns the workflow", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\non:\n  push:\n  pull_request:\n    branches: [main]\n")}}, want: []string{"build"}, wantErr: `<nil>`},
		{name: "when ParseExpected with a mapping of events whose value is pull_request then returns no workflow", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non:\n  push: pull_request\n")}}, want: []string{}, wantErr: `<nil>`},
		{name: "when ParseExpected with a pull_request filter that is not a list then returns the workflow", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\non:\n  pull_request:\n    branches: main\n")}}, want: []string{"build"}, wantErr: `<nil>`},
		{name: "when ParseExpected with no events then returns no workflow", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\n")}}, want: []string{}, wantErr: `<nil>`},
		{name: "when ParseExpected with a workflow without a name then returns it by its path", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("on: pull_request\n")}}, want: []string{".github/workflows/build.yml"}, wantErr: `<nil>`},
		{name: "when ParseExpected with workflows on pull_request then returns them in their order", files: []WorkflowFile{{Path: ".github/workflows/lint.yml", Content: []byte("name: lint\non: pull_request\n")}, {Path: ".github/workflows/release.yml", Content: []byte("name: release\non: push\n")}, {Path: ".github/workflows/audit.yaml", Content: []byte("name: audit\non: [pull_request]\n")}}, want: []string{"lint", "audit"}, wantErr: `<nil>`},
		{name: "when ParseExpected with a file that is not YAML then returns an error naming its path", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\non: pull_request\n")}, {Path: ".github/workflows/broken.yml", Content: []byte("on: [pull_request\n")}}, want: nil, wantErr: `the workflow .github/workflows/broken.yml is no workflow of YAML: `},
		{name: "when ParseExpected with a list instead of a workflow then returns an error naming its path", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("- pull_request\n")}}, want: nil, wantErr: `the workflow .github/workflows/build.yml is no workflow of YAML: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseExpected(tt.files)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
