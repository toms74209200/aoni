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

func ParseWorkflows(files []WorkflowFile) ([]WorkflowName, error) {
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
		if slices.ContainsFunc(events, func(event *yaml.Node) bool { return event.Value == "pull_request" }) {
			expected = append(expected, WorkflowName(cmp.Or(workflow.Name, file.Path)))
		}
	}
	return expected, nil
}
