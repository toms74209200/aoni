package change

import (
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"
)

type TOMLEntry struct {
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
	Needs   []string
	Size    Size
}

func ParseChecks(files []CheckFile) ([]Check, error) {
	checks := make([]Check, 0, len(files))
	for _, file := range files {
		var fields struct {
			Command string   `toml:"command"`
			Needs   []string `toml:"needs"`
			Size    any      `toml:"size"`
		}
		if _, err := toml.Decode(string(file.Content), &fields); err != nil {
			return nil, fmt.Errorf("the configuration of the check %q is not TOML in the shape of a check: %w", file.Name, err)
		}
		if fields.Command == "" {
			return nil, fmt.Errorf("the configuration of the check %q has no command, or an empty one", file.Name)
		}
		var size Size
		switch s := fields.Size.(type) {
		case nil:
			size = Unsized{}
		case string:
			sized, known := map[string]TestSize{"small": Small{}, "medium": Medium{}, "large": Large{}}[s]
			if !known {
				return nil, fmt.Errorf("the configuration of the check %q has the size %q, which is not small, medium or large", file.Name, s)
			}
			size = Sized{Size: sized}
		default:
			return nil, fmt.Errorf("the configuration of the check %q has a size that is not a string", file.Name)
		}
		checks = append(checks, Check{Name: file.Name, Command: Command(fields.Command), Needs: fields.Needs, Size: size})
	}
	return checks, nil
}

func ParseTOMLEntries(names []string) []TOMLEntry {
	entries := make([]TOMLEntry, 0, len(names))
	for _, file := range names {
		if name, ok := strings.CutSuffix(file, ".toml"); ok {
			entries = append(entries, TOMLEntry{File: file, Name: name})
		}
	}
	return entries
}
