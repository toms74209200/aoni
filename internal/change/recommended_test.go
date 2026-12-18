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
		want      []map[string]any
		wantErr   error
	}{
		{name: "when RecommendedPolicies with no choices then returns shampoo's recommended policies in name order, each its text marked for review", wantNames: []string{"assertions", "comments", "dead-code", "errors", "functions", "overfitting", "pull-requests", "reuse", "scope", "tests"}, want: []map[string]any{
			{"review": true, "text": "Every test asserts what the code must do: none asserts nothing or restates the implementation."},
			{"review": true, "text": "A comment says what the code cannot: no comment that restates the code."},
			{"review": true, "text": "No code, argument or setting is left unused."},
			{"review": true, "text": "Every error is handled or returned: none is ignored or only logged."},
			{"review": true, "text": "A function adds something its callers would otherwise write: no wrapper used in one place, and no function that only calls one level down."},
			{"review": true, "text": "Code solves the problem, not the test: no hard-coded value or branch for a test's case."},
			{"review": true, "text": "A pull request is one task, kept small: what can merge on its own is a pull request of its own."},
			{"review": true, "text": "What the project or its dependencies already do is used, not written again."},
			{"review": true, "text": "A change does the task and nothing else: no refactoring or reformatting on the way."},
			{"review": true, "text": "Code and tests are two sides of one thing. Tests are as many small tests\nas possible.\n- Code with side effects is tested by medium or larger tests, written knowing their cost\n- DAMP over DRY\n- Arrange-Act-Assert"},
		}, wantErr: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RecommendedPolicies()

			if err != tt.wantErr {
				t.Fatalf("RecommendedPolicies() error = %v, want %v", err, tt.wantErr)
			}
			names := []string{}
			decoded := []map[string]any{}
			for _, file := range got {
				var fields map[string]any
				if _, err := toml.Decode(string(file.Content), &fields); err != nil {
					t.Fatalf("%s is not TOML: %v", file.Name, err)
				}
				names = append(names, file.Name)
				decoded = append(decoded, fields)
			}
			if !reflect.DeepEqual(names, tt.wantNames) || !reflect.DeepEqual(decoded, tt.want) {
				t.Errorf("RecommendedPolicies() = %q, %v, want %q, %v", names, decoded, tt.wantNames, tt.want)
			}
		})
	}
}
