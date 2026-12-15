//go:build small

package change

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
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

func TestParseWorkflows(t *testing.T) {
	tests := []struct {
		name    string
		files   []WorkflowFile
		changed Changed
		want    []WorkflowName
		wantErr string
	}{
		{name: "when ParseWorkflows with no workflows then returns no names", files: nil, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on of pull_request then returns its name", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\non: pull_request\n")}}, want: []WorkflowName{"build"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on of another event then returns no names", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non: push\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on as a list naming pull_request then returns its name", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\non: [push, pull_request]\n")}}, want: []WorkflowName{"build"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on as a list leaving out pull_request then returns no names", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non: [push, workflow_dispatch]\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on as a mapping keyed by pull_request with filters then returns its name", files: []WorkflowFile{{Path: ".github/workflows/audit.yaml", Content: []byte("name: audit\non:\n  pull_request:\n    branches: [main]\n")}}, changed: Changed{Base: "main"}, want: []WorkflowName{"audit"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with on as a mapping holding pull_request as a value then returns no names", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non:\n  push: pull_request\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with no on then returns no names", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\n")}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with no name then returns its path", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("on: pull_request\n")}}, want: []WorkflowName{".github/workflows/build.yml"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with workflows then returns their names in their order", files: []WorkflowFile{{Path: ".github/workflows/lint.yml", Content: []byte("name: lint\non: pull_request\n")}, {Path: ".github/workflows/build.yml", Content: []byte("name: build\non: pull_request\n")}}, want: []WorkflowName{"lint", "build"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with branches leaving out the base then returns no names", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non:\n  pull_request:\n    branches: [main]\n")}}, changed: Changed{Base: "master", Paths: []string{"a.go"}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with branches-ignore taking in the base then returns no names", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non:\n  pull_request:\n    branches-ignore: ['release/*']\n")}}, changed: Changed{Base: "release/1.0", Paths: []string{"a.go"}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with branches-ignore leaving out the base then returns its name", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non:\n  pull_request:\n    branches-ignore: ['release/*']\n")}}, changed: Changed{Base: "master", Paths: []string{"a.go"}}, want: []WorkflowName{"release"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths taking in a path then returns its name", files: []WorkflowFile{{Path: ".github/workflows/go.yml", Content: []byte("name: go\non:\n  pull_request:\n    paths: ['src/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md", "src/a.go"}}, want: []WorkflowName{"go"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths taking in no path then returns no names", files: []WorkflowFile{{Path: ".github/workflows/go.yml", Content: []byte("name: go\non:\n  pull_request:\n    paths: ['src/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md"}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths-ignore taking in every path then returns no names", files: []WorkflowFile{{Path: ".github/workflows/go.yml", Content: []byte("name: go\non:\n  pull_request:\n    paths-ignore: ['docs/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md", "docs/b.md"}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths-ignore leaving out a path then returns its name", files: []WorkflowFile{{Path: ".github/workflows/go.yml", Content: []byte("name: go\non:\n  pull_request:\n    paths-ignore: ['docs/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md", "src/a.go"}}, want: []WorkflowName{"go"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with paths-ignore taking in every path under paths taking one in then returns its name", files: []WorkflowFile{{Path: ".github/workflows/go.yml", Content: []byte("name: go\non:\n  pull_request:\n    paths: ['src/**']\n    paths-ignore: ['src/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"src/a.go"}}, want: []WorkflowName{"go"}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with branches matching but paths not then returns no names", files: []WorkflowFile{{Path: ".github/workflows/go.yml", Content: []byte("name: go\non:\n  pull_request:\n    branches: [master]\n    paths: ['src/**']\n")}}, changed: Changed{Base: "master", Paths: []string{"docs/a.md"}}, want: []WorkflowName{}, wantErr: `<nil>`},
		{name: "when ParseWorkflows with a filter that is not a list then returns an error naming its path", files: []WorkflowFile{{Path: ".github/workflows/release.yml", Content: []byte("name: release\non:\n  pull_request:\n    branches: main\n")}}, changed: Changed{Base: "main"}, want: nil, wantErr: `the filters of pull_request of the workflow .github/workflows/release.yml are no lists of patterns: `},
		{name: "when ParseWorkflows with a pattern that is not a regular expression then returns an error naming its path", files: []WorkflowFile{{Path: ".github/workflows/go.yml", Content: []byte("name: go\non:\n  pull_request:\n    paths: ['[a']\n")}}, changed: Changed{Base: "master"}, want: nil, wantErr: `the filters of pull_request of the workflow .github/workflows/go.yml are no lists of patterns: "[a" is no pattern`},
		{name: "when ParseWorkflows with a file that is not YAML then returns an error naming its path", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: build\non: pull_request\n")}, {Path: ".github/workflows/broken.yml", Content: []byte("on: [pull_request\n")}}, want: nil, wantErr: `the workflow .github/workflows/broken.yml is no workflow of YAML: `},
		{name: "when ParseWorkflows with a list instead of a workflow then returns an error naming its path", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("- pull_request\n")}}, want: nil, wantErr: `the workflow .github/workflows/build.yml is no workflow of YAML: `},
		{name: "when ParseWorkflows with a name that is a list then returns an error naming its path", files: []WorkflowFile{{Path: ".github/workflows/build.yml", Content: []byte("name: [a]\non: pull_request\n")}}, want: nil, wantErr: `the workflow .github/workflows/build.yml is no workflow of YAML: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseWorkflows(tt.files, tt.changed)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestPatternsUnmarshalYAML(t *testing.T) {
	tests := []struct {
		name    string
		globs   string
		want    patterns
		wantErr string
	}{
		{name: "when UnmarshalYAML with a double star then returns a pattern of any characters", globs: `['src/**']`, want: patterns{including{expr: regexp.MustCompile(`^src/.*$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with a star then returns a pattern of any characters but a slash", globs: `['*.go']`, want: patterns{including{expr: regexp.MustCompile(`^[^/]*\.go$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with a question mark a plus or a range then returns them as a regular expression", globs: `['v[0-9]+.x?']`, want: patterns{including{expr: regexp.MustCompile(`^v[0-9]+\.x?$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with a pattern led by an exclamation mark then returns it excluding", globs: `['**.go', '!vendor/**']`, want: patterns{including{expr: regexp.MustCompile(`^.*\.go$`)}, excluding{expr: regexp.MustCompile(`^vendor/.*$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with other characters then returns them quoted", globs: `['a(b)|c$']`, want: patterns{including{expr: regexp.MustCompile(`^a\(b\)\|c\$$`)}}, wantErr: `<nil>`},
		{name: "when UnmarshalYAML with an empty pattern then returns an error", globs: `['']`, want: nil, wantErr: `"" is no pattern`},
		{name: "when UnmarshalYAML with an exclamation mark alone then returns an error", globs: `['!']`, want: nil, wantErr: `"!" is no pattern`},
		{name: "when UnmarshalYAML with a pattern that is not a regular expression then returns an error", globs: `['[a']`, want: nil, wantErr: `"[a" is no pattern`},
		{name: "when UnmarshalYAML with a string instead of a list then returns an error", globs: `main`, want: nil, wantErr: `yaml: unmarshal errors:`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got patterns

			err := yaml.Unmarshal([]byte(tt.globs), &got)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestPatternsTakeIn(t *testing.T) {
	tests := []struct {
		name     string
		patterns patterns
		names    []string
		want     []string
	}{
		{name: "when takeIn with no patterns then returns no names", patterns: patterns{}, names: []string{"main"}, want: []string{}},
		{name: "when takeIn with a pattern matching a name then returns it", patterns: patterns{including{expr: regexp.MustCompile(`^release/.*$`)}}, names: []string{"main", "release/1.0"}, want: []string{"release/1.0"}},
		{name: "when takeIn with an excluding pattern after a matching one then returns the name left out", patterns: patterns{including{expr: regexp.MustCompile(`^.*\.go$`)}, excluding{expr: regexp.MustCompile(`^vendor/.*$`)}}, names: []string{"vendor/a.go", "a.go"}, want: []string{"a.go"}},
		{name: "when takeIn with a matching pattern after an excluding one then returns the name taken back in", patterns: patterns{excluding{expr: regexp.MustCompile(`^release/.*$`)}, including{expr: regexp.MustCompile(`^release/1\.0$`)}}, names: []string{"release/1.0", "release/2.0"}, want: []string{"release/1.0"}},
		{name: "when takeIn with only an excluding pattern then returns no names", patterns: patterns{excluding{expr: regexp.MustCompile(`^main$`)}}, names: []string{"main", "develop"}, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.patterns.takeIn(tt.names)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
