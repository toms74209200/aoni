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
	ID      PolicyID
	Text    string
	Example Example
	Review  bool
}

//sumtype:decl
type Example interface {
	example()
	fmt.Stringer
}

type NoExample struct{}

type GivenExample string

func (NoExample) example()    {}
func (GivenExample) example() {}

func (NoExample) String() string {
	return ""
}

func (e GivenExample) String() string {
	return "\n" + string(e) + "\n"
}

type Policies []Policy

var policyID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func ParsePolicies(files []PolicyFile) (Policies, error) {
	policies := Policies{}
	for _, file := range files {
		id, err := parsePolicyID(file.Name)
		if err != nil {
			return nil, fmt.Errorf(".shampoo/policies/%s.toml is named by no id of a policy: %w", file.Name, err)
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
			return nil, fmt.Errorf(".shampoo/policies/%s.toml has no text: a policy needs a text that is not empty", file.Name)
		}
		var example Example = NoExample{}
		if given := strings.TrimSpace(fields.Example); given != "" {
			example = GivenExample(given)
		}
		policies = append(policies, Policy{ID: id, Text: text, Example: example, Review: fields.Review})
	}
	return policies, nil
}

func parsePolicyID(name string) (PolicyID, error) {
	if !policyID.MatchString(name) {
		return "", errors.New("an id is words of lowercase letters and digits joined by single hyphens")
	}
	return PolicyID(name), nil
}

func (p Policies) Text() string {
	var text strings.Builder
	if len(p) > 0 {
		text.WriteString("# Policies of this project (.shampoo/policies/)\n")
		for _, policy := range p {
			fmt.Fprintf(&text, "\n## %s\n\n%s\n%s", policy.ID, policy.Text, policy.Example)
		}
		text.WriteString("\n")
	}
	text.WriteString(asking)
	return text.String()
}

const asking = `# Asking a human (aoni)

When the policies and the agreed scope of the change do not settle a decision,
or a policy tells you to ask, do not decide it: ask a human with aoni ask,
giving the question as JSON on stdin:

    echo '{"decision": "...", "alternatives": "...", "tradeoffs": "..."}' | aoni ask

- decision: what is to be decided
- alternatives: how else it could be built
- tradeoffs: what each costs, such as ease of use

The change then waits in Asking, and the work stops until the answer comes.
`
