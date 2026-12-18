//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParsePolicies(t *testing.T) {
	tests := []struct {
		name    string
		files   []PolicyFile
		want    Policies
		wantErr string
	}{
		{name: "when ParsePolicies with no policies then returns none", files: []PolicyFile{}, want: Policies{}, wantErr: `<nil>`},
		{name: "when ParsePolicies with policies for review, not for review and without review then returns them in their order marked as their review says", files: []PolicyFile{{Name: "tests", Content: []byte("review = true\ntext = 't'\n")}, {Name: "naming", Content: []byte("review = false\ntext = 'n'\n")}, {Name: "layout", Content: []byte("text = 'l'\n")}}, want: Policies{{ID: "tests", Text: "t", Example: NoExample{}, Review: true}, {ID: "naming", Text: "n", Example: NoExample{}}, {ID: "layout", Text: "l", Example: NoExample{}}}, wantErr: `<nil>`},
		{name: "when ParsePolicies with a text and an example then returns them trimmed", files: []PolicyFile{{Name: "functions", Content: []byte("text = '''\nNo wrappers.\n'''\nexample = '''\nfmt.Println(greeting)\n'''\n")}}, want: Policies{{ID: "functions", Text: "No wrappers.", Example: GivenExample("fmt.Println(greeting)")}}, wantErr: `<nil>`},
		{name: "when ParsePolicies with an indented example then returns it trimmed as shampoo does, its inner lines keeping their indentation", files: []PolicyFile{{Name: "functions", Content: []byte("text = 't'\nexample = '''\n    if ok {\n        return\n    }\n'''\n")}}, want: Policies{{ID: "functions", Text: "t", Example: GivenExample("if ok {\n        return\n    }")}}, wantErr: `<nil>`},
		{name: "when ParsePolicies with an empty example then returns the text with no example", files: []PolicyFile{{Name: "functions", Content: []byte("text = 't'\nexample = ''\n")}}, want: Policies{{ID: "functions", Text: "t", Example: NoExample{}}}, wantErr: `<nil>`},
		{name: "when ParsePolicies with a policy that is not TOML then returns an error naming its file", files: []PolicyFile{{Name: "functions", Content: []byte("text = 'unclosed\n")}}, want: nil, wantErr: `.shampoo/policies/functions.toml is not TOML in the shape of a policy, with its text and its example strings and its review a boolean: `},
		{name: "when ParsePolicies with a review that is a string then returns an error naming its file", files: []PolicyFile{{Name: "tests", Content: []byte("review = \"true\"\ntext = 't'\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml is not TOML in the shape of a policy, with its text and its example strings and its review a boolean: `},
		{name: "when ParsePolicies with a text that is not a string then returns an error naming its file", files: []PolicyFile{{Name: "tests", Content: []byte("text = 1\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml is not TOML in the shape of a policy, with its text and its example strings and its review a boolean: `},
		{name: "when ParsePolicies with an example that is not a string then returns an error naming its file", files: []PolicyFile{{Name: "tests", Content: []byte("text = 't'\nexample = 1\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml is not TOML in the shape of a policy, with its text and its example strings and its review a boolean: `},
		{name: "when ParsePolicies with an unknown key then returns an error naming its file and the key", files: []PolicyFile{{Name: "tests", Content: []byte("text = 't'\nfoo = 1\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml has keys a policy does not have: [foo]`},
		{name: "when ParsePolicies with no text then returns an error naming its file", files: []PolicyFile{{Name: "tests", Content: []byte("review = true\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml has no text: a policy needs a text that is not empty`},
		{name: "when ParsePolicies with a text of spaces then returns an error naming its file", files: []PolicyFile{{Name: "tests", Content: []byte("text = '  '\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml has no text: a policy needs a text that is not empty`},
		{name: "when ParsePolicies with an empty text then returns an error naming its file", files: []PolicyFile{{Name: "tests", Content: []byte("text = ''\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml has no text: a policy needs a text that is not empty`},
		{name: "when ParsePolicies with a malformed policy after a valid one then returns an error naming the malformed one", files: []PolicyFile{{Name: "layout", Content: []byte("text = 'l'\n")}, {Name: "tests", Content: []byte("text = ''\n")}}, want: nil, wantErr: `.shampoo/policies/tests.toml has no text`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePolicies(tt.files)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParsePoliciesID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr string
	}{
		{name: "when ParsePolicies with an id of one word then returns the policy", id: "tests", wantErr: `<nil>`},
		{name: "when ParsePolicies with an id of words and digits joined by hyphens then returns the policy", id: "unit-tests-2", wantErr: `<nil>`},
		{name: "when ParsePolicies with an id with an uppercase letter then returns an error naming its file", id: "Tests", wantErr: `.shampoo/policies/Tests.toml is named by no id of a policy`},
		{name: "when ParsePolicies with an id with an underscore then returns an error naming its file", id: "unit_tests", wantErr: `.shampoo/policies/unit_tests.toml is named by no id of a policy`},
		{name: "when ParsePolicies with an id with a double hyphen then returns an error naming its file", id: "unit--tests", wantErr: `.shampoo/policies/unit--tests.toml is named by no id of a policy`},
		{name: "when ParsePolicies with an id with a leading hyphen then returns an error naming its file", id: "-tests", wantErr: `.shampoo/policies/-tests.toml is named by no id of a policy`},
		{name: "when ParsePolicies with an id with a trailing hyphen then returns an error naming its file", id: "tests-", wantErr: `.shampoo/policies/tests-.toml is named by no id of a policy`},
		{name: "when ParsePolicies with an empty id then returns an error naming its file", id: "", wantErr: `.shampoo/policies/.toml is named by no id of a policy`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParsePolicies([]PolicyFile{{Name: tt.id, Content: []byte("text = 't'\n")}})

			if !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, want %s", err, tt.wantErr)
			}
		})
	}
}

func TestPoliciesText(t *testing.T) {
	tests := []struct {
		name     string
		policies Policies
		prefix   string
		contains []string
		absent   []string
	}{
		{name: "when Text with policies then returns each under its id with its text and its example before asking a human", policies: Policies{{ID: "layout", Text: "main.go runs.", Example: GivenExample("main.go")}, {ID: "functions", Text: "No wrappers.", Example: NoExample{}, Review: true}}, prefix: "# Policies of this project (.shampoo/policies/)\n\n## layout\n\nmain.go runs.\n\nmain.go\n\n## functions\n\nNo wrappers.\n\n# Asking a human (aoni)\n", contains: []string{`{"decision": "...", "alternatives": "...", "tradeoffs": "..."}' | aoni ask`, "waits in Asking", "until the answer comes.\n"}, absent: []string{"shampoo ask", "without waiting"}},
		{name: "when Text with no policies then returns only asking a human", policies: Policies{}, prefix: "# Asking a human (aoni)\n", contains: []string{`{"decision": "...", "alternatives": "...", "tradeoffs": "..."}' | aoni ask`, "waits in Asking", "until the answer comes.\n"}, absent: []string{"# Policies of this project", "shampoo ask", "without waiting"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.policies.Text()

			if !strings.HasPrefix(got, tt.prefix) {
				t.Errorf("got %q, want it to start with %q", got, tt.prefix)
			}
			for _, part := range tt.contains {
				if !strings.Contains(got, part) {
					t.Errorf("got %q, want it with %q", got, part)
				}
			}
			for _, part := range tt.absent {
				if strings.Contains(got, part) {
					t.Errorf("got %q, want it without %q", got, part)
				}
			}
		})
	}
}

func TestPoliciesJudge(t *testing.T) {
	tests := []struct {
		name     string
		policies Policies
		named    Named
		wantErr  string
	}{
		{name: "when Judge with a policy marked for review then returns no violation", policies: Policies{{ID: "layout", Text: "t", Example: NoExample{}}, {ID: "functions", Text: "t", Example: NoExample{}, Review: true}, {ID: "tests", Text: "t", Example: NoExample{}, Review: true}}, named: Named{policies: []said{{path: "findings[0].policy", word: "functions"}}}, wantErr: `<nil>`},
		{name: "when Judge with a policy not marked for review then returns it naming the policies marked for review", policies: Policies{{ID: "layout", Text: "t", Example: NoExample{}}, {ID: "functions", Text: "t", Example: NoExample{}, Review: true}, {ID: "tests", Text: "t", Example: NoExample{}, Review: true}}, named: Named{policies: []said{{path: "findings[0].policy", word: "layout"}}}, wantErr: `findings[0].policy "layout" is not marked for review in .shampoo/policies/layout.toml; name one of the policies marked for review ["functions" "tests"]`},
		{name: "when Judge with a policy with no file then returns that it does not exist naming the policies marked for review", policies: Policies{{ID: "layout", Text: "t", Example: NoExample{}}, {ID: "functions", Text: "t", Example: NoExample{}, Review: true}, {ID: "tests", Text: "t", Example: NoExample{}, Review: true}}, named: Named{policies: []said{{path: "findings[1].policy", word: "naming"}}}, wantErr: `findings[1].policy "naming" does not exist as .shampoo/policies/naming.toml; name one of the policies marked for review ["functions" "tests"]`},
		{name: "when Judge with no policy marked for review then returns the violation naming none", policies: Policies{{ID: "functions", Text: "t", Example: NoExample{}}}, named: Named{policies: []said{{path: "findings[0].policy", word: "functions"}}}, wantErr: `findings[0].policy "functions" is not marked for review in .shampoo/policies/functions.toml; name one of the policies marked for review []`},
		{name: "when Judge with two policies refused then returns each on a line of its own", policies: Policies{{ID: "layout", Text: "t", Example: NoExample{}}, {ID: "functions", Text: "t", Example: NoExample{}, Review: true}, {ID: "tests", Text: "t", Example: NoExample{}, Review: true}}, named: Named{policies: []said{{order: order{finding: 0}, path: "findings[0].policy", word: "layout"}, {order: order{finding: 1}, path: "findings[1].policy", word: "naming"}}}, wantErr: "findings[0].policy \"layout\" is not marked for review in .shampoo/policies/layout.toml; name one of the policies marked for review [\"functions\" \"tests\"]\nfindings[1].policy \"naming\" does not exist as .shampoo/policies/naming.toml; name one of the policies marked for review [\"functions\" \"tests\"]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.policies.Judge(tt.named).Err()

			if fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
