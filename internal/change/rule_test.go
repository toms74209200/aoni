//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/BurntSushi/toml"
)

func TestParseRulesProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRules with a check and a judge in each configuration then returns the rules in their order", property: func(names []string, checks []string, first rune, code int) bool {
			files := make([]RuleFile, 0, len(names))
			want := make([]Rule, 0, len(names))
			for i := range min(len(names), len(checks)) {
				check := string(first) + checks[i]
				content, err := toml.Marshal(map[string]any{"check": check, "judge": map[string]any{"exit": map[string]string{fmt.Sprint(code): "not-applies", "other": "applies"}}})
				if err != nil {
					return false
				}
				files = append(files, RuleFile{Name: names[i], Content: content})
				want = append(want, Rule{Name: names[i], Check: check, Judge: Judge{Codes: map[int]Judgment{code: NotApplies{}}, Other: Applies{}}})
			}
			got, err := ParseRules(files)
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseRules with keys besides the check and the judge then returns the rule without them", property: func(name string, check string, key string, value string, first rune) bool {
			content, err := toml.Marshal(map[string]any{"check": string(first) + check, "x" + key: value, "judge": map[string]any{"exit": map[string]string{"other": "workflow-failure"}}})
			if err != nil {
				return false
			}
			got, err := ParseRules([]RuleFile{{Name: name, Content: content}})
			return err == nil && reflect.DeepEqual(got, []Rule{{Name: name, Check: string(first) + check, Judge: Judge{Codes: map[int]Judgment{}, Other: WorkflowFailure{}}}})
		}},
		{name: "when ParseRules with a judge mapping an exit to an unknown outcome then returns an error naming the rule", property: func(name string, check string, first rune, outcome string) bool {
			content, err := toml.Marshal(map[string]any{"check": string(first) + check, "judge": map[string]any{"exit": map[string]string{"other": "x" + outcome}}})
			if err != nil {
				return false
			}
			got, err := ParseRules([]RuleFile{{Name: name, Content: content}})
			return got == nil && fmt.Sprint(err) == fmt.Sprintf("the judge of the rule %q maps the exit other to %q, which is none of applies, not-applies and workflow-failure", name, "x"+outcome)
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

func TestParseRules(t *testing.T) {
	tests := []struct {
		name    string
		files   []RuleFile
		want    []Rule
		wantErr string
	}{
		{name: "when ParseRules with no configuration then returns no rules", files: nil, want: []Rule{}, wantErr: `<nil>`},
		{name: "when ParseRules with the judge of a review requirement rule then returns each exit mapped", files: []RuleFile{{Name: "dependency-updates", Content: []byte("rule = \"Patch and minor dependency updates need no human review.\"\ncheck = \"dependency-bump\"\npaths = [\"go.mod\", \"go.sum\"]\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", 1 = \"not-applies\", other = \"workflow-failure\" } }\n")}}, want: []Rule{{Name: "dependency-updates", Check: "dependency-bump", Judge: Judge{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with a negative exit code then returns it mapped", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\njudge = { exit = { -1 = \"workflow-failure\", other = \"applies\" } }\n")}}, want: []Rule{{Name: "r", Check: "c", Judge: Judge{Codes: map[int]Judgment{-1: WorkflowFailure{}}, Other: Applies{}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with no check then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("judge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the configuration of the rule "r" has no check, or an empty one`},
		{name: "when ParseRules with an empty check then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"\"\njudge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the configuration of the rule "r" has no check, or an empty one`},
		{name: "when ParseRules with no judge then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\n")}}, wantErr: `the judge of the rule "r" maps no other exit`},
		{name: "when ParseRules with a judge mapping no other exit then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\njudge = { exit = { 0 = \"applies\", 1 = \"not-applies\" } }\n")}}, wantErr: `the judge of the rule "r" maps no other exit`},
		{name: "when ParseRules with a judge mapping a key that is no exit code then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\njudge = { exit = { one = \"applies\", other = \"applies\" } }\n")}}, wantErr: `the judge of the rule "r" maps "one", which is neither an exit code nor other`},
		{name: "when ParseRules with the task-failure of shampoo then returns an error naming the rule", files: []RuleFile{{Name: "lint", Content: []byte("check = \"lint\"\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, wantErr: `the judge of the rule "lint" maps the exit 1 to "task-failure", which is none of applies, not-applies and workflow-failure`},
		{name: "when ParseRules with a configuration that is not TOML then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check: c\n")}}, wantErr: `the configuration of the rule "r" is not TOML in the shape of a rule: `},
		{name: "when ParseRules with a table for the check then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = { name = \"c\" }\n")}}, wantErr: `the configuration of the rule "r" is not TOML in the shape of a rule: `},
		{name: "when ParseRules with a malformed configuration after a valid one then returns an error naming the malformed rule", files: []RuleFile{{Name: "a", Content: []byte("check = \"c\"\njudge = { exit = { other = \"applies\" } }\n")}, {Name: "b", Content: []byte("check =\n")}}, wantErr: `the configuration of the rule "b" is not TOML in the shape of a rule: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRules(tt.files)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
