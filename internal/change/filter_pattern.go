package change

import (
	"fmt"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

//sumtype:decl
type pattern interface {
	pattern()
}

type including struct {
	expr *regexp.Regexp
}

type excluding struct {
	expr *regexp.Regexp
}

type patterns []pattern

func (including) pattern() {}
func (excluding) pattern() {}

func (p *patterns) UnmarshalYAML(node *yaml.Node) error {
	var globs []string
	if err := node.Decode(&globs); err != nil {
		return err
	}
	for _, glob := range globs {
		negated := strings.HasPrefix(glob, "!")
		body := strings.TrimPrefix(glob, "!")
		var expr strings.Builder
		for i := 0; i < len(body); i++ {
			switch {
			case strings.HasPrefix(body[i:], "**"):
				expr.WriteString(".*")
				i++
			case body[i] == '*':
				expr.WriteString("[^/]*")
			case strings.ContainsRune("?+[]", rune(body[i])):
				expr.WriteByte(body[i])
			default:
				expr.WriteString(regexp.QuoteMeta(body[i : i+1]))
			}
		}
		compiled, err := regexp.Compile("^" + expr.String() + "$")
		switch {
		case err != nil || body == "":
			return fmt.Errorf("%q is no pattern", glob)
		case negated:
			*p = append(*p, excluding{expr: compiled})
		default:
			*p = append(*p, including{expr: compiled})
		}
	}
	return nil
}

func (p patterns) takeIn(names []string) []string {
	taken := []string{}
	for _, name := range names {
		in := false
		for _, each := range p {
			switch q := each.(type) {
			case including:
				in = in || q.expr.MatchString(name)
			case excluding:
				in = in && !q.expr.MatchString(name)
			}
		}
		if in {
			taken = append(taken, name)
		}
	}
	return taken
}
