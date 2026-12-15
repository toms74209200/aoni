package change

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

type WorkflowEntry string

type WorkflowName string

type WorkflowFile struct {
	Path    string
	Content []byte
}

//sumtype:decl
type baseFilter interface {
	expects(changed Changed) bool
}

type anyBase struct{}

type onBranches struct {
	patterns patterns
}

type ignoringBranches struct {
	patterns patterns
}

type onBranchesIgnoring struct {
	on       onBranches
	ignoring ignoringBranches
}

//sumtype:decl
type filesFilter interface {
	expects(changed Changed) bool
}

type anyFiles struct{}

type onPaths struct {
	patterns patterns
}

type ignoringPaths struct {
	patterns patterns
}

type pullRequestFilters struct {
	base  baseFilter
	files filesFilter
}

func ParseWorkflowEntries(names []string) []WorkflowEntry {
	entries := []WorkflowEntry{}
	for _, suffix := range []string{".yml", ".yaml"} {
		for _, name := range names {
			if strings.HasSuffix(name, suffix) {
				entries = append(entries, WorkflowEntry(name))
			}
		}
	}
	return entries
}

func (anyBase) expects(Changed) bool { return true }

func (b onBranches) expects(changed Changed) bool {
	return len(b.patterns.takeIn([]string{changed.Base})) > 0
}

func (b ignoringBranches) expects(changed Changed) bool {
	return len(b.patterns.takeIn([]string{changed.Base})) == 0
}

func (b onBranchesIgnoring) expects(changed Changed) bool {
	return b.on.expects(changed) && b.ignoring.expects(changed)
}

func (anyFiles) expects(Changed) bool { return true }

func (f onPaths) expects(changed Changed) bool {
	return len(f.patterns.takeIn(changed.Paths)) > 0
}

func (f ignoringPaths) expects(changed Changed) bool {
	return len(f.patterns.takeIn(changed.Paths)) < len(changed.Paths)
}

func (f *pullRequestFilters) UnmarshalYAML(node *yaml.Node) error {
	var lists struct {
		Branches       patterns `yaml:"branches"`
		BranchesIgnore patterns `yaml:"branches-ignore"`
		Paths          patterns `yaml:"paths"`
		PathsIgnore    patterns `yaml:"paths-ignore"`
	}
	if err := node.Decode(&lists); err != nil {
		return err
	}
	switch {
	case len(lists.Branches) > 0 && len(lists.BranchesIgnore) > 0:
		f.base = onBranchesIgnoring{on: onBranches{patterns: lists.Branches}, ignoring: ignoringBranches{patterns: lists.BranchesIgnore}}
	case len(lists.Branches) > 0:
		f.base = onBranches{patterns: lists.Branches}
	case len(lists.BranchesIgnore) > 0:
		f.base = ignoringBranches{patterns: lists.BranchesIgnore}
	default:
		f.base = anyBase{}
	}
	switch {
	case len(lists.Paths) > 0:
		f.files = onPaths{patterns: lists.Paths}
	case len(lists.PathsIgnore) > 0:
		f.files = ignoringPaths{patterns: lists.PathsIgnore}
	default:
		f.files = anyFiles{}
	}
	return nil
}

func ParseWorkflows(files []WorkflowFile, changed Changed) ([]WorkflowName, error) {
	expected := []WorkflowName{}
	for _, file := range files {
		var workflow struct {
			Name string    `yaml:"name"`
			On   yaml.Node `yaml:"on"`
		}
		if err := yaml.Unmarshal(file.Content, &workflow); err != nil {
			return nil, fmt.Errorf("the workflow %s is no workflow of YAML: %w", file.Path, err)
		}
		var events []*yaml.Node
		switch workflow.On.Kind {
		case yaml.ScalarNode:
			events = []*yaml.Node{&workflow.On}
		case yaml.SequenceNode:
			events = workflow.On.Content
		case yaml.MappingNode:
			for i := 0; i+1 < len(workflow.On.Content); i += 2 {
				events = append(events, workflow.On.Content[i])
			}
		}
		at := slices.IndexFunc(events, func(event *yaml.Node) bool { return event.Value == "pull_request" })
		if at < 0 {
			continue
		}
		filters := pullRequestFilters{base: anyBase{}, files: anyFiles{}}
		if workflow.On.Kind == yaml.MappingNode {
			if err := workflow.On.Content[2*at+1].Decode(&filters); err != nil {
				return nil, fmt.Errorf("the filters of pull_request of the workflow %s are no lists of patterns: %w", file.Path, err)
			}
		}
		if filters.base.expects(changed) && filters.files.expects(changed) {
			expected = append(expected, WorkflowName(cmp.Or(workflow.Name, file.Path)))
		}
	}
	return expected, nil
}
