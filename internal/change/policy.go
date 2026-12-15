package change

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

type PolicyFile struct {
	Name    string
	Content []byte
}

func ParsePolicies(files []PolicyFile) ([]string, error) {
	marked := []string{}
	for _, file := range files {
		var fields struct{ Review bool }
		if _, err := toml.Decode(string(file.Content), &fields); err != nil {
			return nil, fmt.Errorf(".shampoo/policies/%s.toml is not TOML in the shape of a policy, with its review a boolean: %w", file.Name, err)
		}
		if fields.Review {
			marked = append(marked, file.Name)
		}
	}
	return marked, nil
}
