//go:build small

package change

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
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
		{name: "when ParseRules with a check and a judge without transitions in each configuration then returns the rules guarding every transition in their order", property: func(names []string, checks []string, first rune, code int) bool {
			files := make([]RuleFile, 0, len(names))
			want := make([]Rule, 0, len(names))
			for i := range min(len(names), len(checks)) {
				check := string(first) + checks[i]
				content, err := toml.Marshal(map[string]any{"check": check, "judge": map[string]any{"exit": map[string]string{fmt.Sprint(code): "not-applies", "other": "applies"}}})
				if err != nil {
					return false
				}
				files = append(files, RuleFile{Name: names[i], Content: content})
				want = append(want, Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: names[i], HumanReview: Always{}, Check: check, Transitions: []Transition{"edit", "task", "pr", "milestone"}, Judge: ByExit{Rule: names[i], Exit: Exit{Codes: map[int]Judgment{0: Passes{}, code: NotApplies{}}, Other: Applies{}}}})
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
			return err == nil && reflect.DeepEqual(got, []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: name, HumanReview: Always{}, Check: string(first) + check, Transitions: []Transition{"edit", "task", "pr", "milestone"}, Judge: ByExit{Rule: name, Exit: Exit{Codes: map[int]Judgment{0: Passes{}}, Other: WorkflowFailure{}}}}})
		}},
		{name: "when ParseRules with an unchecked rule beside any keys then returns a rule named by its file without a check", property: func(name string, reason string, key string, value string) bool {
			content, err := toml.Marshal(map[string]any{"unchecked": reason, "x" + key: value})
			if err != nil {
				return false
			}
			got, err := ParseRules([]RuleFile{{Name: name, Content: content}})
			return err == nil && reflect.DeepEqual(got, []Rule{Unchecked{Name: name, HumanReview: Always{}}})
		}},
		{name: "when ParseRules with a judge mapping an exit to an unknown outcome then returns an error naming the rule", property: func(name string, check string, first rune, outcome string) bool {
			content, err := toml.Marshal(map[string]any{"check": string(first) + check, "judge": map[string]any{"exit": map[string]string{"other": "x" + outcome}}})
			if err != nil {
				return false
			}
			got, err := ParseRules([]RuleFile{{Name: name, Content: content}})
			return got == nil && fmt.Sprint(err) == fmt.Sprintf("the judge of the rule %q maps the exit other to %q, which is none of applies, not-applies, task-failure, workflow-failure and budget", name, "x"+outcome)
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
		{name: "when ParseRules with the judge of a review requirement rule then returns each exit mapped", files: []RuleFile{{Name: "dependency-updates", Content: []byte("rule = \"Patch and minor dependency updates need no human review.\"\ncheck = \"dependency-bump\"\nhuman_review = \"never\"\njudge = { exit = { 0 = \"applies\", 1 = \"not-applies\", other = \"workflow-failure\" } }\n")}}, want: []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: "dependency-updates", HumanReview: Never{}, Check: "dependency-bump", Transitions: []Transition{"edit", "task", "pr", "milestone"}, Judge: ByExit{Rule: "dependency-updates", Exit: Exit{Codes: map[int]Judgment{0: Applies{}, 1: NotApplies{}}, Other: WorkflowFailure{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with a negative exit code then returns it mapped", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\njudge = { exit = { -1 = \"workflow-failure\", other = \"applies\" } }\n")}}, want: []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: "r", HumanReview: Always{}, Check: "c", Transitions: []Transition{"edit", "task", "pr", "milestone"}, Judge: ByExit{Rule: "r", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, -1: WorkflowFailure{}}, Other: Applies{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with the task-failure and budget of shampoo then returns them mapped with 0 passing", files: []RuleFile{{Name: "coverage", Content: []byte("check = \"test\"\ntransitions = [\"task\"]\njudge = { exit = { 1 = \"task-failure\", 3 = \"budget\", other = \"workflow-failure\" } }\n")}}, want: []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: "coverage", HumanReview: Always{}, Check: "test", Transitions: []Transition{"task"}, Judge: ByExit{Rule: "coverage", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}, 3: Charges{}}, Other: WorkflowFailure{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with transitions then returns the rule guarding them only", files: []RuleFile{{Name: "lint", Content: []byte("check = \"lint\"\ntransitions = [\"edit\", \"pr\", \"milestone\"]\njudge = { exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, want: []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: "lint", HumanReview: Always{}, Check: "lint", Transitions: []Transition{"edit", "pr", "milestone"}, Judge: ByExit{Rule: "lint", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with empty transitions then returns the rule guarding none", files: []RuleFile{{Name: "lint", Content: []byte("check = \"lint\"\ntransitions = []\njudge = { exit = { other = \"workflow-failure\" } }\n")}}, want: []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: "lint", HumanReview: Always{}, Check: "lint", Transitions: []Transition{}, Judge: ByExit{Rule: "lint", Exit: Exit{Codes: map[int]Judgment{0: Passes{}}, Other: WorkflowFailure{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with a judge command then returns a judge by the command with its exits", files: []RuleFile{{Name: "coverage", Content: []byte("check = \"test\"\njudge = { command = \"scripts/judge-coverage.sh out/small.cover\", exit = { 1 = \"task-failure\", other = \"workflow-failure\" } }\n")}}, want: []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: "coverage", HumanReview: Always{}, Check: "test", Transitions: []Transition{"edit", "task", "pr", "milestone"}, Judge: ByCommand{Rule: "coverage", Command: "scripts/judge-coverage.sh out/small.cover", Exit: Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with a budget, a stop and exceptions then returns the rule with them", files: []RuleFile{{Name: "lint", Content: []byte("check = \"lint\"\njudge = { exit = { other = \"workflow-failure\" } }\nbudget = { task = { violations = 0, runs = 1 } }\nstop = { violations = 1, runs = 1 }\nexceptions = { file = \"out/exceptions/lint.txt\", limit = 0 }\n")}}, want: []Rule{Checked{AtTask: Budgeted{Budget: RuleCount{Violations: 0, Runs: 1}, Stop: RuleCount{Violations: 1, Runs: 1}}, AtEdit: Budgeted{Budget: RuleCount{Violations: 10, Runs: 20}, Stop: RuleCount{Violations: 1, Runs: 1}}, Exceptions: ExceptionsFile{File: "out/exceptions/lint.txt", Limit: 0}, Name: "lint", HumanReview: Always{}, Check: "lint", Transitions: []Transition{"edit", "task", "pr", "milestone"}, Judge: ByExit{Rule: "lint", Exit: Exit{Codes: map[int]Judgment{0: Passes{}}, Other: WorkflowFailure{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with the human_review always then returns the rule requiring human review", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\nhuman_review = \"always\"\njudge = { exit = { other = \"applies\" } }\n")}}, want: []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: "r", HumanReview: Always{}, Check: "c", Transitions: []Transition{"edit", "task", "pr", "milestone"}, Judge: ByExit{Rule: "r", Exit: Exit{Codes: map[int]Judgment{0: Passes{}}, Other: Applies{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with the human_review agreed then returns the rule whose human review the agreement decides", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\nhuman_review = \"agreed\"\njudge = { exit = { other = \"applies\" } }\n")}}, want: []Rule{Checked{AtTask: Unbudgeted{}, AtEdit: Unbudgeted{}, Exceptions: Unexcepted{}, Name: "r", HumanReview: Agreed{}, Check: "c", Transitions: []Transition{"edit", "task", "pr", "milestone"}, Judge: ByExit{Rule: "r", Exit: Exit{Codes: map[int]Judgment{0: Passes{}}, Other: Applies{}}}}}, wantErr: `<nil>`},
		{name: "when ParseRules with an unknown human_review then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\nhuman_review = \"sometimes\"\njudge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the rule "r" has the human_review "sometimes", which is none of always, agreed and never`},
		{name: "when ParseRules with an empty human_review then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\nhuman_review = \"\"\njudge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the rule "r" has the human_review "", which is none of always, agreed and never`},
		{name: "when ParseRules with an unchecked rule then returns it without a check", files: []RuleFile{{Name: "black-box", Content: []byte("rule = \"A black-box test uses the product only as its users do.\"\nunchecked = \"Intent, which no check reads.\"\n")}}, want: []Rule{Unchecked{Name: "black-box", HumanReview: Always{}}}, wantErr: `<nil>`},
		{name: "when ParseRules with an unchecked rule with paths and the human_review never then returns it with both", files: []RuleFile{{Name: "dependency-updates", Content: []byte("unchecked = \"Decided by its paths alone.\"\npaths = [\"go.sum\"]\nhuman_review = \"never\"\n")}}, want: []Rule{Unchecked{Name: "dependency-updates", Paths: []*regexp.Regexp{regexp.MustCompile(`^go\.sum$`)}, HumanReview: Never{}}}, wantErr: `<nil>`},
		{name: "when ParseRules with an empty judge command then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\njudge = { command = \"\", exit = { other = \"workflow-failure\" } }\n")}}, wantErr: `the judge of the rule "r" has an empty command`},
		{name: "when ParseRules with an unknown transition then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\ntransitions = [\"merge\"]\njudge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the rule "r" guards "merge", which is none of edit, task, pr and milestone`},
		{name: "when ParseRules with an empty path then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\npaths = [\"\"]\njudge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the rule "r" has the path "", which is empty or holds one of [, ], ! and +`},
		{name: "when ParseRules with a path holding a bracket then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\npaths = [\"[ab].go\"]\njudge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the rule "r" has the path "[ab].go", which is empty or holds one of [, ], ! and +`},
		{name: "when ParseRules with no check then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("judge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the configuration of the rule "r" has no check, or an empty one`},
		{name: "when ParseRules with an empty check then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"\"\njudge = { exit = { other = \"applies\" } }\n")}}, wantErr: `the configuration of the rule "r" has no check, or an empty one`},
		{name: "when ParseRules with no judge then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\n")}}, wantErr: `the judge of the rule "r" maps no other exit`},
		{name: "when ParseRules with a judge mapping no other exit then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\njudge = { exit = { 0 = \"applies\", 1 = \"not-applies\" } }\n")}}, wantErr: `the judge of the rule "r" maps no other exit`},
		{name: "when ParseRules with a judge mapping a key that is no exit code then returns an error naming the rule", files: []RuleFile{{Name: "r", Content: []byte("check = \"c\"\njudge = { exit = { one = \"applies\", other = \"applies\" } }\n")}}, wantErr: `the judge of the rule "r" maps "one", which is neither an exit code nor other`},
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

func TestParseRulesPaths(t *testing.T) {
	tests := []struct {
		name    string
		glob    string
		path    string
		covered bool
	}{
		{name: "when ParseRules with a double star glob then returns paths covering a file at the root", glob: "**.go", path: "main.go", covered: true},
		{name: "when ParseRules with a double star glob then returns paths covering a file in a directory", glob: "**.go", path: "internal/change/rule.go", covered: true},
		{name: "when ParseRules with a double star glob then returns paths not covering another extension", glob: "**.go", path: "README.md", covered: false},
		{name: "when ParseRules with a double star directory glob then returns paths covering a file below it", glob: "tools/**", path: "tools/functions/main.go", covered: true},
		{name: "when ParseRules with a double star directory glob then returns paths not covering the same name elsewhere", glob: "tools/**", path: "internal/tools/x.go", covered: false},
		{name: "when ParseRules with a single star glob then returns paths covering a file at the root", glob: "*.md", path: "README.md", covered: true},
		{name: "when ParseRules with a single star glob then returns paths not covering a file in a directory", glob: "*.md", path: "docs/design.md", covered: false},
		{name: "when ParseRules with a question mark glob then returns paths covering one character", glob: "tools/?/x", path: "tools/a/x", covered: true},
		{name: "when ParseRules with a question mark glob then returns paths covering no character", glob: "tools/?/x", path: "tools//x", covered: true},
		{name: "when ParseRules with a question mark glob then returns paths not covering two characters", glob: "tools/?/x", path: "tools/ab/x", covered: false},
		{name: "when ParseRules with a question mark glob then returns paths not covering a slash", glob: "a?b", path: "a/b", covered: false},
		{name: "when ParseRules with a literal path then returns paths covering it exactly", glob: "go.sum", path: "go.sum", covered: true},
		{name: "when ParseRules with a literal path then returns paths taking its dot literally", glob: "go.sum", path: "goxsum", covered: false},
		{name: "when ParseRules with a literal path then returns paths not covering a longer name", glob: "go.sum", path: "go.sum.orig", covered: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rules, err := ParseRules([]RuleFile{{Name: "r", Content: []byte(fmt.Sprintf("check = \"c\"\npaths = [%q]\njudge = { exit = { other = \"workflow-failure\" } }\n", tt.glob))}})

			var covered []bool
			for _, rule := range rules {
				if checked, ok := rule.(Checked); ok {
					covered = append(covered, slices.ContainsFunc(checked.Paths, func(pattern *regexp.Regexp) bool { return pattern.MatchString(tt.path) }))
				}
			}
			if err != nil || !reflect.DeepEqual(covered, []bool{tt.covered}) {
				t.Errorf("got %#v, %v, want paths covering %q %v", rules, err, tt.path, tt.covered)
			}
		})
	}
}

func TestParseRulesCounts(t *testing.T) {
	tests := []struct {
		name           string
		transitions    string
		limits         string
		wantCounting   RuleCounting
		wantExceptions Exceptions
		wantErr        string
	}{
		{name: "when ParseRules with neither budget nor stop then returns the rule not counted at task", transitions: `["task"]`, limits: "", wantCounting: Unbudgeted{}, wantExceptions: Unexcepted{}, wantErr: `<nil>`},
		{name: "when ParseRules with one budget for every transition then returns it with the default stop at task", transitions: `["task"]`, limits: "budget = { violations = 0, runs = 1 }", wantCounting: Budgeted{Budget: RuleCount{Violations: 0, Runs: 1}, Stop: RuleCount{Violations: 2, Runs: 5}}, wantExceptions: Unexcepted{}, wantErr: `<nil>`},
		{name: "when ParseRules with one stop for every transition then returns it with the default budget at task", transitions: `["task"]`, limits: "stop = { violations = 1, runs = 1 }", wantCounting: Budgeted{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 1, Runs: 1}}, wantExceptions: Unexcepted{}, wantErr: `<nil>`},
		{name: "when ParseRules with a budget of task in a table then returns it at task", transitions: `["task", "pr"]`, limits: "budget = { task = { violations = 5, runs = 20 }, pr = { violations = 1, runs = 1 } }", wantCounting: Budgeted{Budget: RuleCount{Violations: 5, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}, wantExceptions: Unexcepted{}, wantErr: `<nil>`},
		{name: "when ParseRules with a table of counts without task then returns the rule not counted at task", transitions: `["task", "pr"]`, limits: "stop = { pr = { violations = 1, runs = 1 } }", wantCounting: Unbudgeted{}, wantExceptions: Unexcepted{}, wantErr: `<nil>`},
		{name: "when ParseRules with one count for a rule not guarding task then returns the rule not counted at task", transitions: `["pr"]`, limits: "budget = { violations = 2, runs = 20 }", wantCounting: Unbudgeted{}, wantExceptions: Unexcepted{}, wantErr: `<nil>`},
		{name: "when ParseRules with a budget and a stop then returns both at task", transitions: `["task"]`, limits: "budget = { violations = 3, runs = 10 }\nstop = { task = { violations = 2, runs = 3 } }", wantCounting: Budgeted{Budget: RuleCount{Violations: 3, Runs: 10}, Stop: RuleCount{Violations: 2, Runs: 3}}, wantExceptions: Unexcepted{}, wantErr: `<nil>`},
		{name: "when ParseRules with exceptions without a limit then returns the limit of shampoo", transitions: `["task"]`, limits: `exceptions = { file = "out/exceptions/lint.txt" }`, wantCounting: Unbudgeted{}, wantExceptions: ExceptionsFile{File: "out/exceptions/lint.txt", Limit: 3}, wantErr: `<nil>`},
		{name: "when ParseRules with exceptions and a limit then returns both", transitions: `["task"]`, limits: `exceptions = { file = "lint.txt", limit = 0 }`, wantCounting: Unbudgeted{}, wantExceptions: ExceptionsFile{File: "lint.txt", Limit: 0}, wantErr: `<nil>`},
		{name: "when ParseRules with a budget that is not a table then returns an error naming the rule", transitions: `["task"]`, limits: "budget = 3", wantErr: `the budget of the rule "r" is 3, neither a table of violations and runs nor a table of transitions to them`},
		{name: "when ParseRules with a budget of negative violations then returns an error naming the rule", transitions: `["task"]`, limits: "budget = { violations = -1, runs = 20 }", wantErr: `the budget of the rule "r" at task is -1 violations in the latest 20 runs, but runs must be at least 1 and violations from 0 to runs`},
		{name: "when ParseRules with a budget of more violations than runs then returns an error naming the rule", transitions: `["task"]`, limits: "budget = { violations = 21, runs = 20 }", wantErr: `the budget of the rule "r" at task is 21 violations in the latest 20 runs, but runs must be at least 1 and violations from 0 to runs`},
		{name: "when ParseRules with a budget without runs then returns an error naming the rule", transitions: `["task"]`, limits: "budget = { violations = 1 }", wantErr: `the budget of the rule "r" at task is map[string]interface {}{"violations":1}, not a table of violations and runs alone`},
		{name: "when ParseRules with a budget with a key besides violations and runs then returns an error naming the rule", transitions: `["task"]`, limits: "budget = { violations = 1, runs = 20, window = 5 }", wantErr: `the budget of the rule "r" at task is `},
		{name: "when ParseRules with a stop of no violation then returns an error naming the rule", transitions: `["task"]`, limits: "stop = { violations = 0, runs = 5 }", wantErr: `the stop of the rule "r" at task is 0 violations in the latest 5 runs, but runs must be at least 1 and violations from 1 to runs`},
		{name: "when ParseRules with a stop of no run then returns an error naming the rule", transitions: `["task"]`, limits: "stop = { violations = 1, runs = 0 }", wantErr: `the stop of the rule "r" at task is 1 violations in the latest 0 runs, but runs must be at least 1 and violations from 1 to runs`},
		{name: "when ParseRules with a stop of violations that are a string then returns an error naming the rule", transitions: `["task"]`, limits: `stop = { violations = "1", runs = 5 }`, wantErr: `the stop of the rule "r" at task is map[string]interface {}{"runs":5, "violations":"1"}, not a table of violations and runs, both integers`},
		{name: "when ParseRules with a stop of task that is not a table then returns an error naming the rule", transitions: `["task"]`, limits: "stop = { task = 3 }", wantErr: `the stop of the rule "r" at task is 3, not a table of violations and runs alone`},
		{name: "when ParseRules with a stop of a transition the rule does not guard then returns an error naming it", transitions: `["task"]`, limits: "stop = { edit = { violations = 1, runs = 1 } }", wantErr: `the stop of the rule "r" counts the transition "edit", which the rule does not guard`},
		{name: "when ParseRules with a malformed count of another transition then returns an error naming it", transitions: `["task", "pr"]`, limits: "budget = { pr = { violations = 1 } }", wantErr: `the budget of the rule "r" at pr is `},
		{name: "when ParseRules with exceptions that are not a table then returns an error naming the rule", transitions: `["task"]`, limits: "exceptions = 3", wantErr: `the exceptions of the rule "r" are 3, not a table of a file and its limit`},
		{name: "when ParseRules with exceptions without a file then returns an error naming the rule", transitions: `["task"]`, limits: "exceptions = { limit = 3 }", wantErr: `the exceptions of the rule "r" have the file <nil>, not a path inside the repository`},
		{name: "when ParseRules with exceptions of an empty file then returns an error naming the rule", transitions: `["task"]`, limits: `exceptions = { file = "" }`, wantErr: `the exceptions of the rule "r" have the file "", not a path inside the repository`},
		{name: "when ParseRules with exceptions of an absolute file then returns an error naming the rule", transitions: `["task"]`, limits: `exceptions = { file = "/tmp/lint.txt" }`, wantErr: `the exceptions of the rule "r" have the file "/tmp/lint.txt", not a path inside the repository`},
		{name: "when ParseRules with exceptions of a file outside the repository then returns an error naming the rule", transitions: `["task"]`, limits: `exceptions = { file = "../lint.txt" }`, wantErr: `the exceptions of the rule "r" have the file "../lint.txt", not a path inside the repository`},
		{name: "when ParseRules with exceptions of a file that is not a string then returns an error naming the rule", transitions: `["task"]`, limits: `exceptions = { file = 3 }`, wantErr: `the exceptions of the rule "r" have the file 3, not a path inside the repository`},
		{name: "when ParseRules with exceptions of a negative limit then returns an error naming the rule", transitions: `["task"]`, limits: `exceptions = { file = "lint.txt", limit = -1 }`, wantErr: `the exceptions of the rule "r" have the limit -1, not an integer of 0 or more`},
		{name: "when ParseRules with exceptions of a limit that is a string then returns an error naming the rule", transitions: `["task"]`, limits: `exceptions = { file = "lint.txt", limit = "3" }`, wantErr: `the exceptions of the rule "r" have the limit "3", not an integer of 0 or more`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rules, err := ParseRules([]RuleFile{{Name: "r", Content: []byte(fmt.Sprintf("check = \"c\"\ntransitions = %s\njudge = { exit = { other = \"workflow-failure\" } }\n%s\n", tt.transitions, tt.limits))}})

			var gotCounting RuleCounting
			var gotExceptions Exceptions
			for _, rule := range rules {
				if checked, ok := rule.(Checked); ok {
					gotCounting, gotExceptions = checked.AtTask, checked.Exceptions
				}
			}
			if !reflect.DeepEqual(gotCounting, tt.wantCounting) || !reflect.DeepEqual(gotExceptions, tt.wantExceptions) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %#v, %v, want %#v, %#v, %v", gotCounting, gotExceptions, err, tt.wantCounting, tt.wantExceptions, tt.wantErr)
			}
		})
	}
}

func TestParseRulesCountsAtEdit(t *testing.T) {
	tests := []struct {
		name         string
		transitions  string
		limits       string
		wantCounting RuleCounting
	}{
		{name: "when ParseRules with neither budget nor stop then returns the rule not counted at edit", transitions: `["edit"]`, limits: "", wantCounting: Unbudgeted{}},
		{name: "when ParseRules with one budget for every transition then returns it with the default stop at edit", transitions: `["edit"]`, limits: "budget = { violations = 0, runs = 1 }", wantCounting: Budgeted{Budget: RuleCount{Violations: 0, Runs: 1}, Stop: RuleCount{Violations: 8, Runs: 10}}},
		{name: "when ParseRules with one stop for every transition then returns it with the default budget at edit", transitions: `["edit"]`, limits: "stop = { violations = 1, runs = 1 }", wantCounting: Budgeted{Budget: RuleCount{Violations: 10, Runs: 20}, Stop: RuleCount{Violations: 1, Runs: 1}}},
		{name: "when ParseRules with a stop of edit in a table then returns it at edit", transitions: `["edit", "task"]`, limits: "stop = { edit = { violations = 3, runs = 4 }, task = { violations = 1, runs = 1 } }", wantCounting: Budgeted{Budget: RuleCount{Violations: 10, Runs: 20}, Stop: RuleCount{Violations: 3, Runs: 4}}},
		{name: "when ParseRules with a table of counts without edit then returns the rule not counted at edit", transitions: `["edit", "task"]`, limits: "stop = { task = { violations = 8, runs = 10 } }", wantCounting: Unbudgeted{}},
		{name: "when ParseRules with one count for a rule not guarding edit then returns the rule not counted at edit", transitions: `["task"]`, limits: "budget = { violations = 2, runs = 20 }", wantCounting: Unbudgeted{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rules, err := ParseRules([]RuleFile{{Name: "r", Content: []byte(fmt.Sprintf("check = \"c\"\ntransitions = %s\njudge = { exit = { other = \"workflow-failure\" } }\n%s\n", tt.transitions, tt.limits))}})

			var gotCounting RuleCounting
			for _, rule := range rules {
				if checked, ok := rule.(Checked); ok {
					gotCounting = checked.AtEdit
				}
			}
			if err != nil || !reflect.DeepEqual(gotCounting, tt.wantCounting) {
				t.Errorf("got %#v, %v, want %#v", gotCounting, err, tt.wantCounting)
			}
		})
	}
}
