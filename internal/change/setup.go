package change

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

type RecommendedRule struct {
	ID          string
	statement   string
	transitions []string
}

type RecommendedCheck struct {
	Rule    RecommendedRule
	Command Command
	Size    TestSize
	Paths   []string
}

type LintExceptingCheck struct {
	Check      RecommendedCheck
	Exceptions LocalFile
}

//sumtype:decl
type SetupCheck interface {
	files() (RuleFile, CheckFile)
}

func (c LintExceptingCheck) files() (RuleFile, CheckFile) {
	rule, check := c.Check.files()
	rule.Content = append(rule.Content, "\n[exceptions]\n  file = \""+tomlBasicString.Replace(string(c.Exceptions))+"\"\n"...)
	return rule, check
}

func (c RecommendedCheck) files() (RuleFile, CheckFile) {
	transitions := []string{}
	for _, transition := range c.Rule.transitions {
		transitions = append(transitions, `"`+tomlBasicString.Replace(transition)+`"`)
	}
	paths := ""
	if len(c.Paths) > 0 {
		quoted := []string{}
		for _, path := range c.Paths {
			quoted = append(quoted, `"`+tomlBasicString.Replace(path)+`"`)
		}
		paths = "paths = [" + strings.Join(quoted, ", ") + "]\n"
	}
	rule := fmt.Sprintf("rule = \"%s\"\ncheck = \"%s\"\ntransitions = [%s]\n%s\n[judge]\n  [judge.exit]\n    1 = \"task-failure\"\n    other = \"workflow-failure\"\n",
		tomlBasicString.Replace(c.Rule.statement), tomlBasicString.Replace(c.Rule.ID), strings.Join(transitions, ", "), paths)
	command := fmt.Sprintf("command = \"%s\"\nsize = \"%s\"\n", tomlBasicString.Replace(string(c.Command)), c.Size.word())
	return RuleFile{Name: c.Rule.ID, Content: []byte(rule)}, CheckFile{Name: c.Rule.ID, Content: []byte(command)}
}

type Setup struct {
	Checks []SetupCheck
	Views  *ViewsSettings
}

type ViewsSettings struct {
	Content []byte
}

var recommendedRules = map[string]struct {
	statement   string
	transitions []string
	excepting   bool
}{
	"lint":           {statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}, excepting: true},
	"small-tests":    {statement: "Every small test passes.", transitions: []string{"edit", "task", "pr"}},
	"coverage":       {statement: "Small-test coverage is at least the project's threshold.", transitions: []string{"task", "pr"}},
	"commit-message": {statement: "Every commit message follows the project's format.", transitions: []string{"pr"}},
}

var tomlBasicString = strings.NewReplacer(
	"\"", `\"`, "\\", `\\`,
	"\x00", `\u0000`, "\x01", `\u0001`, "\x02", `\u0002`, "\x03", `\u0003`,
	"\x04", `\u0004`, "\x05", `\u0005`, "\x06", `\u0006`, "\x07", `\u0007`,
	"\b", `\b`, "\t", `\t`, "\n", `\n`, "\x0b", `\u000b`,
	"\f", `\f`, "\r", `\r`, "\x0e", `\u000e`, "\x0f", `\u000f`,
	"\x10", `\u0010`, "\x11", `\u0011`, "\x12", `\u0012`, "\x13", `\u0013`,
	"\x14", `\u0014`, "\x15", `\u0015`, "\x16", `\u0016`, "\x17", `\u0017`,
	"\x18", `\u0018`, "\x19", `\u0019`, "\x1a", `\u001a`, "\x1b", `\u001b`,
	"\x1c", `\u001c`, "\x1d", `\u001d`, "\x1e", `\u001e`, "\x1f", `\u001f`,
	"\x7f", `\u007f`,
)

func ParseSetup(input []byte) (Setup, error) {
	var fields struct {
		Checks map[string]struct {
			Command    string   `json:"command"`
			Size       *string  `json:"size"`
			Paths      []string `json:"paths"`
			Exceptions any      `json:"exceptions"`
		} `json:"checks"`
		Views []struct {
			Show         string    `json:"show"`
			In           *string   `json:"in"`
			Paths        *[]string `json:"paths"`
			ChangedLines *int64    `json:"changed-lines"`
			When         *string   `json:"when"`
		} `json:"views"`
	}
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&fields)
	if errors.Is(err, io.EOF) {
		return Setup{}, nil
	}
	if err != nil {
		return Setup{}, fmt.Errorf(`the input of init is not one JSON object {"checks": {"<rule>": {"command", "size", "paths"}}, "views": [{"show", "in", "paths", "changed-lines", "when"}]}: %w`, err)
	}
	if decoder.Decode(&json.RawMessage{}) != io.EOF {
		return Setup{}, errors.New(`the input of init holds more than one JSON object {"checks": {"<rule>": {"command", "size", "paths"}}, "views": [{"show", "in", "paths", "changed-lines", "when"}]}`)
	}
	setup := Setup{}
	for _, id := range slices.Sorted(maps.Keys(fields.Checks)) {
		given := fields.Checks[id]
		rule, recommended := recommendedRules[id]
		if !recommended {
			return Setup{}, fmt.Errorf("the input of init gives a check to %q, which is not a recommended rule: %q", id, slices.Sorted(maps.Keys(recommendedRules)))
		}
		if given.Command == "" {
			return Setup{}, fmt.Errorf("the input of init gives the rule %q a check with no command, or an empty one", id)
		}
		size := TestSize(Small{})
		if given.Size != nil && *given.Size != "" {
			sized, known := testSizeWords[*given.Size]
			if !known {
				return Setup{}, fmt.Errorf("the input of init gives the check of the rule %q the size %q, which is not small, medium or large", id, *given.Size)
			}
			size = sized
		}
		check := RecommendedCheck{Rule: RecommendedRule{ID: id, statement: rule.statement, transitions: rule.transitions}, Command: Command(given.Command), Size: size, Paths: given.Paths}
		if given.Exceptions == nil || given.Exceptions == "" {
			setup.Checks = append(setup.Checks, check)
			continue
		}
		if !rule.excepting {
			return Setup{}, fmt.Errorf("the input of init gives the rule %q the exceptions %#v, but the rule has no exceptions file", id, given.Exceptions)
		}
		file, local := parseLocalFile(given.Exceptions)
		if !local {
			return Setup{}, fmt.Errorf("the input of init gives the rule %q the exceptions %#v, not the path of a file inside the repository", id, given.Exceptions)
		}
		setup.Checks = append(setup.Checks, LintExceptingCheck{Check: check, Exceptions: file})
	}
	var tables []string
	for _, view := range fields.Views {
		table := "[[state-machine.human-review.views]]\nshow = \"" + tomlBasicString.Replace(view.Show) + "\"\n"
		if view.In != nil {
			table += "in = \"" + tomlBasicString.Replace(*view.In) + "\"\n"
		}
		if view.Paths != nil {
			quoted := []string{}
			for _, path := range *view.Paths {
				quoted = append(quoted, `"`+tomlBasicString.Replace(path)+`"`)
			}
			table += "paths = [" + strings.Join(quoted, ", ") + "]\n"
		}
		if view.ChangedLines != nil {
			table += fmt.Sprintf("changed-lines = %d\n", *view.ChangedLines)
		}
		if view.When != nil {
			table += "when = \"" + tomlBasicString.Replace(*view.When) + "\"\n"
		}
		tables = append(tables, table)
	}
	if len(tables) > 0 {
		content := []byte(strings.Join(tables, "\n"))
		if _, err := ParseViews(ParseSettingsFile(content)); err != nil {
			return Setup{}, fmt.Errorf("the input of init gives views that aoni next cannot read: %w", err)
		}
		setup.Views = &ViewsSettings{Content: content}
	}
	return setup, nil
}

func (s Setup) Settings() []Setting {
	settings := []Setting{}
	for _, policy := range RecommendedPolicies() {
		settings = append(settings, policy)
	}
	for _, given := range s.Checks {
		rule, check := given.files()
		settings = append(settings, rule, check)
	}
	if s.Views != nil {
		settings = append(settings, *s.Views)
	}
	return settings
}
