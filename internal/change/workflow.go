package change

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

type WorkflowEntry string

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

func ParseWorkflows(files []WorkflowFile) error {
	for _, file := range files {
		var workflow struct{}
		if err := yaml.Unmarshal(file.Content, &workflow); err != nil {
			return fmt.Errorf("the workflow %s is no workflow of YAML: %w", file.Path, err)
		}
	}
	return nil
}
