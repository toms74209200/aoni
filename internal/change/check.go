package change

import (
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"
)

type CheckEntry struct {
	File string
	Name string
}

type CheckFile struct {
	Name    string
	Content []byte
}

type Command string

type Check struct {
	Name    string
	Command Command
}

func ParseChecks(files []CheckFile) ([]Check, error) {
	checks := make([]Check, 0, len(files))
	for _, file := range files {
		var fields struct {
			Command string `toml:"command"`
		}
		if _, err := toml.Decode(string(file.Content), &fields); err != nil {
			return nil, fmt.Errorf("the configuration of the check %q is not TOML in the shape of a check: %w", file.Name, err)
		}
		if fields.Command == "" {
			return nil, fmt.Errorf("the configuration of the check %q has no command, or an empty one", file.Name)
		}
		checks = append(checks, Check{Name: file.Name, Command: Command(fields.Command)})
	}
	return checks, nil
}

func ParseCheckEntries(names []string) []CheckEntry {
	entries := make([]CheckEntry, 0, len(names))
	for _, file := range names {
		if name, ok := strings.CutSuffix(file, ".toml"); ok {
			entries = append(entries, CheckEntry{File: file, Name: name})
		}
	}
	return entries
}
