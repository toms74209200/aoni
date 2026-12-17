package change

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

type PolicyFile struct {
	Name    string
	Content []byte
}

type PolicyID string

type Policy struct {
	ID         PolicyID
	Paragraphs []string
	Review     bool
}

type Policies []Policy

var policyID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func ParsePolicies(files []PolicyFile) (Policies, error) {
	policies := Policies{}
	for _, file := range files {
		if !policyID.MatchString(file.Name) {
			return nil, fmt.Errorf(".shampoo/policies/%s.toml is named by no id of a policy: an id is words of lowercase letters and digits joined by single hyphens", file.Name)
		}
		var fields struct {
			Text    string `toml:"text"`
			Example string `toml:"example"`
			Review  bool   `toml:"review"`
		}
		meta, err := toml.Decode(string(file.Content), &fields)
		if err != nil {
			return nil, fmt.Errorf(".shampoo/policies/%s.toml is not TOML in the shape of a policy, with its text and its example strings and its review a boolean: %w", file.Name, err)
		}
		if undecoded := meta.Undecoded(); len(undecoded) > 0 {
			return nil, fmt.Errorf(".shampoo/policies/%s.toml has keys a policy does not have: %v", file.Name, undecoded)
		}
		text := strings.TrimSpace(fields.Text)
		if text == "" {
			return nil, errors.New(".shampoo/policies/" + file.Name + ".toml has no text: a policy needs a text that is not empty")
		}
		paragraphs := []string{text}
		if example := strings.TrimSpace(fields.Example); example != "" {
			paragraphs = append(paragraphs, example)
		}
		policies = append(policies, Policy{ID: PolicyID(file.Name), Paragraphs: paragraphs, Review: fields.Review})
	}
	return policies, nil
}
