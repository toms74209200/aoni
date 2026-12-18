//go:build small

package change

import (
	"reflect"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestRecommendedPolicies(t *testing.T) {
	tests := []struct {
		name      string
		wantNames []string
		want      map[string]string
	}{
		{name: "when RecommendedPolicies with no choices then returns shampoo's recommended policies in name order, as shampoo init writes them, each with the policy its file holds", wantNames: []string{"assertions", "comments", "dead-code", "errors", "functions", "overfitting", "pull-requests", "reuse", "scope", "tests"}, want: map[string]string{
			"assertions":    "review = true\ntext = \"Every test asserts what the code must do: none asserts nothing or restates the implementation.\"\n",
			"comments":      "review = true\ntext = \"A comment says what the code cannot: no comment that restates the code.\"\n",
			"dead-code":     "review = true\ntext = \"No code, argument or setting is left unused.\"\n",
			"errors":        "review = true\ntext = \"Every error is handled or returned: none is ignored or only logged.\"\n",
			"functions":     "review = true\ntext = \"A function adds something its callers would otherwise write: no wrapper used in one place, and no function that only calls one level down.\"\n",
			"overfitting":   "review = true\ntext = \"Code solves the problem, not the test: no hard-coded value or branch for a test's case.\"\n",
			"pull-requests": "review = true\ntext = \"A pull request is one task, kept small: what can merge on its own is a pull request of its own.\"\n",
			"reuse":         "review = true\ntext = \"What the project or its dependencies already do is used, not written again.\"\n",
			"scope":         "review = true\ntext = \"A change does the task and nothing else: no refactoring or reformatting on the way.\"\n",
			"tests":         "review = true\ntext = \"Code and tests are two sides of one thing. Tests are as many small tests\\nas possible.\\n- Code with side effects is tested by medium or larger tests, written knowing their cost\\n- DAMP over DRY\\n- Arrange-Act-Assert\"\n",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RecommendedPolicies()

			names := []string{}
			contents := map[string]string{}
			policies := Policies{}
			held := Policies{}
			for _, recommended := range got {
				names = append(names, recommended.File.Name)
				contents[recommended.File.Name] = string(recommended.File.Content)
				var fields struct {
					Text   string
					Review bool
				}
				if _, err := toml.Decode(string(recommended.File.Content), &fields); err != nil {
					t.Fatalf("the file of %s is not TOML: %v", recommended.File.Name, err)
				}
				policies = append(policies, recommended.Policy)
				held = append(held, Policy{ID: PolicyID(recommended.File.Name), Text: fields.Text, Example: NoExample{}, Review: fields.Review})
			}
			if !reflect.DeepEqual(names, tt.wantNames) || !reflect.DeepEqual(contents, tt.want) || !reflect.DeepEqual(policies, held) {
				t.Errorf("RecommendedPolicies() = %q, %q, policies %#v, want %q, %q, policies %#v", names, contents, policies, tt.wantNames, tt.want, held)
			}
		})
	}
}
