//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestRecommendedPolicies(t *testing.T) {
	tests := []struct {
		name      string
		wantNames []string
		want      map[string]string
	}{
		{name: "when RecommendedPolicies with no choices then returns shampoo's recommended policies in name order, as shampoo init writes them", wantNames: []string{"assertions", "comments", "dead-code", "errors", "functions", "overfitting", "pull-requests", "reuse", "scope", "tests"}, want: map[string]string{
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
			for _, recommended := range got {
				file := recommended.File()
				names = append(names, file.Name)
				contents[file.Name] = string(file.Content)
			}
			if !reflect.DeepEqual(names, tt.wantNames) || !reflect.DeepEqual(contents, tt.want) {
				t.Errorf("RecommendedPolicies() = %q, %q, want %q, %q", names, contents, tt.wantNames, tt.want)
			}
		})
	}
}
