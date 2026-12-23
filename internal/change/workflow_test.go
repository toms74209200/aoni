//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"testing/quick"
)

func TestParseWorkflows(t *testing.T) {
	tests := []struct {
		name    string
		root    string
		files   fstest.MapFS
		changed Changed
		want    []WorkflowName
		wantErr string
	}{
		{name: "when ParseWorkflows with no workflows then returns no names", files: nil, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on of pull_request then returns its name", files: fstest.MapFS{".github/workflows/build.yml": {Data: []byte("name: build\non: pull_request\n")}}, want: []WorkflowName{"build"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on of another event then returns no names", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non: push\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on as a list naming pull_request then returns its name", files: fstest.MapFS{".github/workflows/build.yml": {Data: []byte("name: build\non: [push, pull_request]\n")}}, want: []WorkflowName{"build"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on as a list leaving out pull_request then returns no names", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non: [push, workflow_dispatch]\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on as a mapping keyed by pull_request with filters then returns its name", files: fstest.MapFS{".github/workflows/audit.yaml": {Data: []byte("name: audit\non:\n  pull_request:\n    branches: [main]\n")}}, changed: Changed{Base: "main"}, want: []WorkflowName{"audit"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on as a mapping holding pull_request as a value then returns no names", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non:\n  push: pull_request\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with no on then returns no names", files: fstest.MapFS{".github/workflows/build.yml": {Data: []byte("name: build\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with no name then returns its path", files: fstest.MapFS{".github/workflows/build.yml": {Data: []byte("on: pull_request\n")}}, want: []WorkflowName{".github/workflows/build.yml"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with workflows then returns their names in the order of their files", files: fstest.MapFS{".github/workflows/lint.yml": {Data: []byte("name: lint\non: pull_request\n")}, ".github/workflows/build.yml": {Data: []byte("name: build\non: pull_request\n")}}, want: []WorkflowName{"build", "lint"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with a yaml file before a yml file then returns the name of the yml file first", files: fstest.MapFS{".github/workflows/audit.yaml": {Data: []byte("name: audit\non: pull_request\n")}, ".github/workflows/build.yml": {Data: []byte("name: build\non: pull_request\n")}}, want: []WorkflowName{"build", "audit"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with files of other suffixes then returns no names", files: fstest.MapFS{".github/workflows/README.md": {Data: []byte("on: pull_request\n")}, ".github/workflows/build.yml.bak": {Data: []byte("on: pull_request\n")}, ".github/workflows/build.YML": {Data: []byte("on: pull_request\n")}, ".github/workflows/yml": {Data: []byte("on: pull_request\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with a workflow under another directory then returns no names", files: fstest.MapFS{".github/ci.yml": {Data: []byte("on: pull_request\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths taking in a path then returns its name", files: fstest.MapFS{".github/workflows/go.yml": {Data: []byte("name: go\non:\n  pull_request:\n    paths: ['src/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md", "src/a.go"}}, want: []WorkflowName{"go"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths taking in no path then returns no names", files: fstest.MapFS{".github/workflows/go.yml": {Data: []byte("name: go\non:\n  pull_request:\n    paths: ['src/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md"}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths-ignore taking in every path then returns no names", files: fstest.MapFS{".github/workflows/go.yml": {Data: []byte("name: go\non:\n  pull_request:\n    paths-ignore: ['docs/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md", "docs/b.md"}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths-ignore leaving out a path then returns its name", files: fstest.MapFS{".github/workflows/go.yml": {Data: []byte("name: go\non:\n  pull_request:\n    paths-ignore: ['docs/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md", "src/a.go"}}, want: []WorkflowName{"go"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths-ignore taking in every path under paths taking one in then returns its name", files: fstest.MapFS{".github/workflows/go.yml": {Data: []byte("name: go\non:\n  pull_request:\n    paths: ['src/**']\n    paths-ignore: ['src/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"src/a.go"}}, want: []WorkflowName{"go"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with branches matching but paths not then returns no names", files: fstest.MapFS{".github/workflows/go.yml": {Data: []byte("name: go\non:\n  pull_request:\n    branches: [master]\n    paths: ['src/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md"}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with a filter that is not a list then returns an error naming its path", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non:\n  pull_request:\n    branches: main\n")}}, changed: Changed{Base: "main"}, want: nil, wantErr: `the filters of pull_request of the workflow .github/workflows/release.yml are no lists of patterns: `},
		{name: "when ParseWorkflows with a pattern that is not a regular expression then returns an error naming its path", files: fstest.MapFS{".github/workflows/go.yml": {Data: []byte("name: go\non:\n  pull_request:\n    paths: ['[a']\n")}}, changed: Changed{Base: "master"}, want: nil, wantErr: `the filters of pull_request of the workflow .github/workflows/go.yml are no lists of patterns: "[a" is no pattern`},
		{name: "when ParseWorkflows with a file that is not YAML then returns an error naming its path", files: fstest.MapFS{".github/workflows/build.yml": {Data: []byte("name: build\non: pull_request\n")}, ".github/workflows/broken.yml": {Data: []byte("on: [pull_request\n")}}, want: nil, wantErr: `the workflow .github/workflows/broken.yml is no workflow of YAML: `},
		{name: "when ParseWorkflows with a list instead of a workflow then returns an error naming its path", files: fstest.MapFS{".github/workflows/build.yml": {Data: []byte("- pull_request\n")}}, want: nil, wantErr: `the workflow .github/workflows/build.yml is no workflow of YAML: `},
		{name: "when ParseWorkflows with a name that is a list then returns an error naming its path", files: fstest.MapFS{".github/workflows/build.yml": {Data: []byte("name: [a]\non: pull_request\n")}}, want: nil, wantErr: `the workflow .github/workflows/build.yml is no workflow of YAML: `},
		{name: "when ParseWorkflows with a root then returns the workflow under it without a name by its path from the root", root: "repo", files: fstest.MapFS{"repo/.github/workflows/build.yml": {Data: []byte("on: pull_request\n")}}, want: []WorkflowName{".github/workflows/build.yml"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with a file where the workflows directory goes then returns an error naming its path under the root", root: "repo", files: fstest.MapFS{"repo/.github/workflows": {}}, want: nil, wantErr: `cannot read the workflows: readdir repo/.github/workflows: not implemented`},
		{name: "when ParseWorkflows with a file that is not YAML before one that cannot be read then returns the error of the read", files: fstest.MapFS{".github/workflows/broken.yml": {Data: []byte("on: [pull_request\n")}, ".github/workflows/ci.yml/a": {}}, want: nil, wantErr: `cannot read the workflows: read .github/workflows/ci.yml: invalid argument`},
		{name: "when ParseWorkflows with a directory named like a workflow then returns an error naming its path under the root", root: "repo", files: fstest.MapFS{"repo/.github/workflows/ci.yml/a": {}}, want: nil, wantErr: `cannot read the workflows: read repo/.github/workflows/ci.yml: invalid argument`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseWorkflows(tt.root, tt.files.ReadDir, tt.files.ReadFile, tt.changed)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseWorkflowsProperties(t *testing.T) {
	tests := []struct {
		name  string
		root  string
		files fstest.MapFS
		base  string
		want  []WorkflowName
	}{
		{name: "when ParseWorkflows with branches leaving out the base then returns no names", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non:\n  pull_request:\n    branches: [main]\n")}}, base: "master", want: []WorkflowName{}},
		{name: "when ParseWorkflows with branches-ignore taking in the base then returns no names", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non:\n  pull_request:\n    branches-ignore: ['release/*']\n")}}, base: "release/1.0", want: []WorkflowName{}},
		{name: "when ParseWorkflows with branches-ignore leaving out the base then returns its name", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non:\n  pull_request:\n    branches-ignore: ['release/*']\n")}}, base: "master", want: []WorkflowName{"release"}},
		{name: "when ParseWorkflows with branches taking in the base and branches-ignore taking it in then returns no names", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non:\n  pull_request:\n    branches: ['release/*']\n    branches-ignore: ['release/1.0']\n")}}, base: "release/1.0", want: []WorkflowName{}},
		{name: "when ParseWorkflows with branches taking in the base and branches-ignore leaving it out then returns its name", files: fstest.MapFS{".github/workflows/release.yml": {Data: []byte("name: release\non:\n  pull_request:\n    branches: ['release/*']\n    branches-ignore: ['release/1.0']\n")}}, base: "release/2.0", want: []WorkflowName{"release"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(paths []string) bool {
				got, err := ParseWorkflows(tt.root, tt.files.ReadDir, tt.files.ReadFile, Changed{Base: tt.base, Paths: paths})

				return reflect.DeepEqual(got, tt.want) && err == nil
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
