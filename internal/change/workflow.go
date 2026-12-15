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
		var filters struct {
			Branches       patterns `yaml:"branches"`
			BranchesIgnore patterns `yaml:"branches-ignore"`
			Paths          patterns `yaml:"paths"`
			PathsIgnore    patterns `yaml:"paths-ignore"`
		}
		if workflow.On.Kind == yaml.MappingNode {
			if err := workflow.On.Content[2*at+1].Decode(&filters); err != nil {
				return nil, fmt.Errorf("the filters of pull_request of the workflow %s are no lists of patterns: %w", file.Path, err)
			}
		}
		base := []string{changed.Base}
		expects := (len(filters.Branches) == 0 || len(filters.Branches.takeIn(base)) > 0) && (len(filters.BranchesIgnore) == 0 || len(filters.BranchesIgnore.takeIn(base)) == 0)
		switch {
		case len(filters.Paths) > 0:
			expects = expects && len(filters.Paths.takeIn(changed.Paths)) > 0
		case len(filters.PathsIgnore) > 0:
			expects = expects && len(filters.PathsIgnore.takeIn(changed.Paths)) < len(changed.Paths)
		}
		if expects {
			expected = append(expected, WorkflowName(cmp.Or(workflow.Name, file.Path)))
		}
	}
	return expected, nil
}
