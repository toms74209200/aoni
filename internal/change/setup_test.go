//go:build small

package change

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"testing"
	"testing/quick"

	"github.com/BurntSushi/toml"
)

func TestParseSetup(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Setup
		wantErr bool
	}{
		{name: "when ParseSetup with an empty input then returns no check", input: "", want: Setup{}},
		{name: "when ParseSetup with no checks then returns no check", input: `{}`, want: Setup{}},
		{name: "when ParseSetup with checks holding no rule then returns no check", input: `{"checks": {}}`, want: Setup{}},
		{name: "when ParseSetup with a check with no size then returns it small", input: `{"checks": {"lint": {"command": "make lint"}}}`, want: Setup{Checks: []SetupCheck{
			RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: "make lint", Size: Small{}},
		}}},
		{name: "when ParseSetup with an empty size then returns it small", input: `{"checks": {"lint": {"command": "make lint", "size": ""}}}`, want: Setup{Checks: []SetupCheck{
			RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: "make lint", Size: Small{}},
		}}},
		{name: "when ParseSetup with every recommended rule then returns their checks in the order of their ids", input: `{"checks": {"lint": {"command": "make lint", "size": "small"}, "small-tests": {"command": "go test ./...", "paths": ["**/*.go", "go.mod"]}, "coverage": {"command": "scripts/coverage.sh", "size": "medium"}, "commit-message": {"command": "scripts/commit-message.sh", "size": "large"}}}`, want: Setup{Checks: []SetupCheck{
			RecommendedCheck{Rule: RecommendedRule{ID: "commit-message", statement: "Every commit message follows the project's format.", transitions: []string{"pr"}}, Command: "scripts/commit-message.sh", Size: Large{}},
			RecommendedCheck{Rule: RecommendedRule{ID: "coverage", statement: "Small-test coverage is at least the project's threshold.", transitions: []string{"task", "pr"}}, Command: "scripts/coverage.sh", Size: Medium{}},
			RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: "make lint", Size: Small{}},
			RecommendedCheck{Rule: RecommendedRule{ID: "small-tests", statement: "Every small test passes.", transitions: []string{"edit", "task", "pr"}}, Command: "go test ./...", Size: Small{}, Paths: []string{"**/*.go", "go.mod"}},
		}}},
		{name: "when ParseSetup with exceptions on lint then returns the lint check excepting into the file", input: `{"checks": {"lint": {"command": "make lint", "exceptions": "out/exceptions/lint.txt"}}}`, want: Setup{Checks: []SetupCheck{
			LintExceptingCheck{Check: RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: "make lint", Size: Small{}}, Exceptions: "out/exceptions/lint.txt"},
		}}},
		{name: "when ParseSetup with empty exceptions on lint then returns the check without exceptions", input: `{"checks": {"lint": {"command": "make lint", "exceptions": ""}}}`, want: Setup{Checks: []SetupCheck{RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: "make lint", Size: Small{}}}}},
		{name: "when ParseSetup with null exceptions on lint then returns the check without exceptions", input: `{"checks": {"lint": {"command": "make lint", "exceptions": null}}}`, want: Setup{Checks: []SetupCheck{RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: "make lint", Size: Small{}}}}},
		{name: "when ParseSetup with empty exceptions on another rule then returns the check without exceptions", input: `{"checks": {"small-tests": {"command": "go test ./...", "exceptions": ""}}}`, want: Setup{Checks: []SetupCheck{RecommendedCheck{Rule: RecommendedRule{ID: "small-tests", statement: "Every small test passes.", transitions: []string{"edit", "task", "pr"}}, Command: "go test ./...", Size: Small{}}}}},
		{name: "when ParseSetup with null exceptions on another rule then returns the check without exceptions", input: `{"checks": {"small-tests": {"command": "go test ./...", "exceptions": null}}}`, want: Setup{Checks: []SetupCheck{RecommendedCheck{Rule: RecommendedRule{ID: "small-tests", statement: "Every small test passes.", transitions: []string{"edit", "task", "pr"}}, Command: "go test ./...", Size: Small{}}}}},
		{name: "when ParseSetup with exceptions on another rule then returns an error", input: `{"checks": {"small-tests": {"command": "go test ./...", "exceptions": "out/exceptions/lint.txt"}}}`, wantErr: true},
		{name: "when ParseSetup with exceptions that are a number then returns an error", input: `{"checks": {"lint": {"command": "make lint", "exceptions": 3}}}`, wantErr: true},
		{name: "when ParseSetup with exceptions that are a list then returns an error", input: `{"checks": {"lint": {"command": "make lint", "exceptions": ["out/exceptions/lint.txt"]}}}`, wantErr: true},
		{name: "when ParseSetup with exceptions that are an object then returns an error", input: `{"checks": {"lint": {"command": "make lint", "exceptions": {"file": "out/exceptions/lint.txt"}}}}`, wantErr: true},
		{name: "when ParseSetup with exceptions of an absolute path then returns an error", input: `{"checks": {"lint": {"command": "make lint", "exceptions": "/tmp/lint.txt"}}}`, wantErr: true},
		{name: "when ParseSetup with exceptions starting outside the repository then returns an error", input: `{"checks": {"lint": {"command": "make lint", "exceptions": "../lint.txt"}}}`, wantErr: true},
		{name: "when ParseSetup with exceptions leading out of the repository once cleaned then returns an error", input: `{"checks": {"lint": {"command": "make lint", "exceptions": "out/../../lint.txt"}}}`, wantErr: true},
		{name: "when ParseSetup with a rule that is not recommended then returns an error", input: `{"checks": {"style": {"command": "make style"}}}`, wantErr: true},
		{name: "when ParseSetup with a rule that is not recommended among recommended ones then returns an error", input: `{"checks": {"lint": {"command": "make lint"}, "style": {"command": "make style"}}}`, wantErr: true},
		{name: "when ParseSetup with an empty command then returns an error", input: `{"checks": {"lint": {"command": ""}}}`, wantErr: true},
		{name: "when ParseSetup with no command then returns an error", input: `{"checks": {"lint": {}}}`, wantErr: true},
		{name: "when ParseSetup with a null check then returns an error", input: `{"checks": {"lint": null}}`, wantErr: true},
		{name: "when ParseSetup with a size other than small, medium and large then returns an error", input: `{"checks": {"lint": {"command": "make lint", "size": "huge"}}}`, wantErr: true},
		{name: "when ParseSetup with a key a check does not have then returns an error", input: `{"checks": {"lint": {"command": "make lint", "timeout": 60}}}`, wantErr: true},
		{name: "when ParseSetup with a command that is not a string then returns an error", input: `{"checks": {"lint": {"command": 3}}}`, wantErr: true},
		{name: "when ParseSetup with a size that is not a string then returns an error", input: `{"checks": {"lint": {"command": "make lint", "size": 1}}}`, wantErr: true},
		{name: "when ParseSetup with paths that are not a list then returns an error", input: `{"checks": {"small-tests": {"command": "go test ./...", "paths": "**/*.go"}}}`, wantErr: true},
		{name: "when ParseSetup with tasks then returns an error", input: `{"tasks": "todo.md", "checks": {"lint": {"command": "make lint"}}}`, wantErr: true},
		{name: "when ParseSetup with checks that are not an object then returns an error", input: `{"checks": ["lint"]}`, wantErr: true},
		{name: "when ParseSetup with input that is not JSON then returns an error", input: `not JSON`, wantErr: true},
		{name: "when ParseSetup with a JSON object cut short then returns an error", input: `{"checks": {`, wantErr: true},
		{name: "when ParseSetup with two JSON objects then returns an error", input: `{} {}`, wantErr: true},
		{name: "when ParseSetup with an empty list of views then returns no views", input: `{"views": []}`, want: Setup{}},
		{name: "when ParseSetup with views then returns them in order with the keys given", input: `{"views": [{"show": "screenshot", "in": "HTML", "paths": ["web/**"]}, {"show": "diagram", "changed-lines": 1000}, {"show": "diagram", "when": "the flow \"changes\""}, {"show": "diff", "in": "difit"}]}`, want: Setup{Views: Views{{Show: "screenshot", In: new("HTML"), Occasion: Touching{Paths: []Glob{{Text: "web/**", Pattern: regexp.MustCompile(`^web/.*$`)}}}}, {Show: "diagram", Occasion: Reaching{Lines: 1000}}, {Show: "diagram", Occasion: Conditioned{Condition: "the flow \"changes\""}}, {Show: "diff", In: new("difit"), Occasion: Whenever{}}}}},
		{name: "when ParseSetup with views that are not a list then returns an error", input: `{"views": {"show": "diff"}}`, wantErr: true},
		{name: "when ParseSetup with a view with no show then returns an error", input: `{"views": [{"in": "difit"}]}`, wantErr: true},
		{name: "when ParseSetup with a show other than the four then returns an error", input: `{"views": [{"show": "video"}]}`, wantErr: true},
		{name: "when ParseSetup with a key a view does not have then returns an error", input: `{"views": [{"show": "diff", "tool": "difit"}]}`, wantErr: true},
		{name: "when ParseSetup with a view with paths and when then returns an error", input: `{"views": [{"show": "diagram", "paths": ["web/**"], "when": "the flow changes"}]}`, wantErr: true},
		{name: "when ParseSetup with changed-lines that are not whole then returns an error", input: `{"views": [{"show": "diagram", "changed-lines": 1.5}]}`, wantErr: true},
		{name: "when ParseSetup with negative changed-lines then returns an error", input: `{"views": [{"show": "diagram", "changed-lines": -1}]}`, wantErr: true},
		{name: "when ParseSetup with a path holding a bracket then returns an error", input: `{"views": [{"show": "screenshot", "paths": ["web/[a]"]}]}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSetup([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || (err != nil) != tt.wantErr {
				t.Errorf("ParseSetup(%q) = %v, %v, want %v, error %v", tt.input, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseSetupProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseSetup with a check of any command and paths then returns them", property: func(first rune, rest string, paths []string) bool {
			command := "c" + string(first) + rest
			input, err := json.Marshal(map[string]any{"checks": map[string]any{"coverage": map[string]any{"command": command, "paths": paths}}})
			if err != nil {
				return false
			}

			got, err := ParseSetup(input)

			return err == nil && len(got.Checks) == 1 && reflect.DeepEqual(got.Checks[0], SetupCheck(RecommendedCheck{Rule: RecommendedRule{ID: "coverage", statement: "Small-test coverage is at least the project's threshold.", transitions: []string{"task", "pr"}}, Command: Command(command), Size: Small{}, Paths: paths}))
		}},
		{name: "when ParseSetup with exceptions of any file inside the repository on lint then returns the lint check excepting into it", property: func(command, name string) bool {
			file := fmt.Sprintf("out/%x.txt", name)
			input, err := json.Marshal(map[string]any{"checks": map[string]any{"lint": map[string]any{"command": "c" + command, "exceptions": file}}})
			if err != nil {
				return false
			}

			got, err := ParseSetup(input)

			return err == nil && reflect.DeepEqual(got.Checks, []SetupCheck{LintExceptingCheck{Check: RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: Command("c" + command), Size: Small{}}, Exceptions: LocalFile(file)}})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSetupSettings(t *testing.T) {
	tests := []struct {
		name         string
		setup        Setup
		wantPolicies []string
		wantRules    map[string]string
		wantChecks   map[string]string
	}{
		{name: "when Settings with no check then returns the recommended policies alone", setup: Setup{}, wantPolicies: []string{"assertions", "comments", "dead-code", "errors", "functions", "overfitting", "pull-requests", "reuse", "scope", "tests"}, wantRules: map[string]string{}, wantChecks: map[string]string{}},
		{name: "when Settings with every recommended rule then returns each rule and its check as shampoo init writes them", setup: Setup{Checks: []SetupCheck{
			RecommendedCheck{Rule: RecommendedRule{ID: "commit-message", statement: "Every commit message follows the project's format.", transitions: []string{"pr"}}, Command: "scripts/commit-message.sh", Size: Large{}},
			RecommendedCheck{Rule: RecommendedRule{ID: "coverage", statement: "Small-test coverage is at least the project's threshold.", transitions: []string{"task", "pr"}}, Command: "scripts/coverage.sh", Size: Medium{}},
			RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: "make lint", Size: Small{}},
			RecommendedCheck{Rule: RecommendedRule{ID: "small-tests", statement: "Every small test passes.", transitions: []string{"edit", "task", "pr"}}, Command: "go test ./...", Size: Small{}, Paths: []string{"**/*.go", "go.mod"}},
		}}, wantPolicies: []string{"assertions", "comments", "dead-code", "errors", "functions", "overfitting", "pull-requests", "reuse", "scope", "tests"}, wantRules: map[string]string{
			"lint":           "rule = \"The code passes the project's linter.\"\ncheck = \"lint\"\ntransitions = [\"edit\", \"task\", \"pr\"]\n\n[judge]\n  [judge.exit]\n    1 = \"task-failure\"\n    other = \"workflow-failure\"\n",
			"small-tests":    "rule = \"Every small test passes.\"\ncheck = \"small-tests\"\ntransitions = [\"edit\", \"task\", \"pr\"]\npaths = [\"**/*.go\", \"go.mod\"]\n\n[judge]\n  [judge.exit]\n    1 = \"task-failure\"\n    other = \"workflow-failure\"\n",
			"coverage":       "rule = \"Small-test coverage is at least the project's threshold.\"\ncheck = \"coverage\"\ntransitions = [\"task\", \"pr\"]\n\n[judge]\n  [judge.exit]\n    1 = \"task-failure\"\n    other = \"workflow-failure\"\n",
			"commit-message": "rule = \"Every commit message follows the project's format.\"\ncheck = \"commit-message\"\ntransitions = [\"pr\"]\n\n[judge]\n  [judge.exit]\n    1 = \"task-failure\"\n    other = \"workflow-failure\"\n",
		}, wantChecks: map[string]string{
			"lint":           "command = \"make lint\"\nsize = \"small\"\n",
			"small-tests":    "command = \"go test ./...\"\nsize = \"small\"\n",
			"coverage":       "command = \"scripts/coverage.sh\"\nsize = \"medium\"\n",
			"commit-message": "command = \"scripts/commit-message.sh\"\nsize = \"large\"\n",
		}},
		{name: "when Settings with paths given empty then returns the rule without paths", setup: Setup{Checks: []SetupCheck{
			RecommendedCheck{Rule: RecommendedRule{ID: "small-tests", statement: "Every small test passes.", transitions: []string{"edit", "task", "pr"}}, Command: "go test ./...", Size: Small{}, Paths: []string{}},
		}}, wantPolicies: []string{"assertions", "comments", "dead-code", "errors", "functions", "overfitting", "pull-requests", "reuse", "scope", "tests"}, wantRules: map[string]string{
			"small-tests": "rule = \"Every small test passes.\"\ncheck = \"small-tests\"\ntransitions = [\"edit\", \"task\", \"pr\"]\n\n[judge]\n  [judge.exit]\n    1 = \"task-failure\"\n    other = \"workflow-failure\"\n",
		}, wantChecks: map[string]string{
			"small-tests": "command = \"go test ./...\"\nsize = \"small\"\n",
		}},
		{name: "when Settings with a lint check excepting into a file then returns the rule with its exceptions after the judge", setup: Setup{Checks: []SetupCheck{
			LintExceptingCheck{Check: RecommendedCheck{Rule: RecommendedRule{ID: "lint", statement: "The code passes the project's linter.", transitions: []string{"edit", "task", "pr"}}, Command: "make lint", Size: Small{}, Paths: []string{"**/*.go"}}, Exceptions: "out/exceptions/lint.txt"},
		}}, wantPolicies: []string{"assertions", "comments", "dead-code", "errors", "functions", "overfitting", "pull-requests", "reuse", "scope", "tests"}, wantRules: map[string]string{
			"lint": "rule = \"The code passes the project's linter.\"\ncheck = \"lint\"\ntransitions = [\"edit\", \"task\", \"pr\"]\npaths = [\"**/*.go\"]\n\n[judge]\n  [judge.exit]\n    1 = \"task-failure\"\n    other = \"workflow-failure\"\n\n[exceptions]\n  file = \"out/exceptions/lint.txt\"\n",
		}, wantChecks: map[string]string{
			"lint": "command = \"make lint\"\nsize = \"small\"\n",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.setup.Settings()

			policies := []string{}
			rules := map[string]string{}
			checks := map[string]string{}
			for _, setting := range got {
				switch s := setting.(type) {
				case RecommendedPolicy:
					policies = append(policies, s.File().Name)
				case RuleFile:
					rules[s.Name] = string(s.Content)
				case CheckFile:
					checks[s.Name] = string(s.Content)
				case ViewsSettings:
				}
			}
			if !reflect.DeepEqual(policies, tt.wantPolicies) || !reflect.DeepEqual(rules, tt.wantRules) || !reflect.DeepEqual(checks, tt.wantChecks) || err != nil {
				t.Errorf("Settings() = %q, %q, %q, %v, want %q, %q, %q", policies, rules, checks, err, tt.wantPolicies, tt.wantRules, tt.wantChecks)
			}
		})
	}
}

func TestSetupSettingsViews(t *testing.T) {
	tests := []struct {
		name    string
		setup   Setup
		want    []Setting
		wantLen int
	}{
		{name: "when Settings with views then returns them after the checks as tables of the settings in order with the keys given", setup: Setup{Checks: []SetupCheck{RecommendedCheck{Rule: RecommendedRule{ID: "lint"}, Command: "make lint", Size: Small{}}}, Views: Views{{Show: "screenshot", In: new("HTML"), Occasion: Touching{Paths: []Glob{{Text: "web/**", Pattern: regexp.MustCompile(`^web/.*$`)}}}}, {Show: "diagram", Occasion: Reaching{Lines: 1000}}, {Show: "diagram", Occasion: Conditioned{Condition: "the flow \"changes\""}}, {Show: "diff", In: new("difit"), Occasion: Whenever{}}}}, want: []Setting{ViewsSettings{Content: []byte("[state-machine]\n[state-machine.human-review]\n\n[[state-machine.human-review.views]]\nshow = \"screenshot\"\nin = \"HTML\"\npaths = [\"web/**\"]\n\n[[state-machine.human-review.views]]\nshow = \"diagram\"\nchanged-lines = 1000\n\n[[state-machine.human-review.views]]\nshow = \"diagram\"\nwhen = \"the flow \\\"changes\\\"\"\n\n[[state-machine.human-review.views]]\nshow = \"diff\"\nin = \"difit\"\n")}}, wantLen: 13},
		{name: "when Settings with no views then returns no settings for them", setup: Setup{Checks: []SetupCheck{RecommendedCheck{Rule: RecommendedRule{ID: "lint"}, Command: "make lint", Size: Small{}}}}, want: []Setting{CheckFile{Name: "lint", Content: []byte("command = \"make lint\"\nsize = \"small\"\n")}}, wantLen: 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.setup.Settings()

			if len(got) != tt.wantLen || !reflect.DeepEqual(got[tt.wantLen-len(tt.want):], tt.want) || err != nil {
				t.Errorf("Settings() = %q, %v, want %d settings ending with %q", got, err, tt.wantLen, tt.want)
			}
		})
	}
}

func TestSetupSettingsProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Settings with a check of any command and paths then returns the check and the rule holding them as TOML", property: func(id, command string, paths []string) bool {
			setup := Setup{Checks: []SetupCheck{RecommendedCheck{Rule: RecommendedRule{ID: id}, Command: Command(command), Size: Large{}, Paths: paths}}}

			got, err := setup.Settings()
			if err != nil {
				return false
			}

			var check struct {
				Command string `toml:"command"`
				Size    string `toml:"size"`
			}
			var rule struct {
				Check string   `toml:"check"`
				Paths []string `toml:"paths"`
			}
			for _, setting := range got {
				var err error
				switch s := setting.(type) {
				case RecommendedPolicy:
				case RuleFile:
					_, err = toml.Decode(string(s.Content), &rule)
				case CheckFile:
					_, err = toml.Decode(string(s.Content), &check)
				case ViewsSettings:
				}
				if err != nil {
					return false
				}
			}
			return check.Command == command && check.Size == "large" && rule.Check == id && len(rule.Paths) == len(paths) && (len(paths) == 0 || reflect.DeepEqual(rule.Paths, paths))
		}},
		{name: "when Settings with views of any in, when and changed-lines then returns them as TOML holding each key given as written", property: func(in, when string, lines uint32) bool {
			setup := Setup{Views: Views{{Show: "overview", Occasion: Whenever{}}, {Show: "screenshot", In: &in, Occasion: Touching{Paths: []Glob{{Text: "web/**", Pattern: regexp.MustCompile(`^web/.*$`)}}}}, {Show: "diagram", Occasion: Reaching{Lines: Tally(lines)}}, {Show: "diff", In: &in, Occasion: Conditioned{Condition: when}}}}

			got, err := setup.Settings()
			if err != nil {
				return false
			}

			written, isViews := got[len(got)-1].(ViewsSettings)
			var read map[string]any
			_, err = toml.Decode(string(written.Content), &read)
			return isViews && err == nil && reflect.DeepEqual(read, map[string]any{"state-machine": map[string]any{"human-review": map[string]any{"views": []map[string]any{
				{"show": "overview"},
				{"show": "screenshot", "in": in, "paths": []any{"web/**"}},
				{"show": "diagram", "changed-lines": int64(lines)},
				{"show": "diff", "in": in, "when": when},
			}}}})
		}},
		{name: "when Settings with a lint check excepting into any file then returns the rule holding the file as TOML", property: func(id, command, file string) bool {
			setup := Setup{Checks: []SetupCheck{LintExceptingCheck{Check: RecommendedCheck{Rule: RecommendedRule{ID: id}, Command: Command(command), Size: Small{}}, Exceptions: LocalFile(file)}}}

			got, err := setup.Settings()
			if err != nil {
				return false
			}

			var rule struct {
				Exceptions struct {
					File string `toml:"file"`
				} `toml:"exceptions"`
			}
			for _, setting := range got {
				if s, isRule := setting.(RuleFile); isRule {
					if _, err := toml.Decode(string(s.Content), &rule); err != nil {
						return false
					}
				}
			}
			return rule.Exceptions.File == file
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
