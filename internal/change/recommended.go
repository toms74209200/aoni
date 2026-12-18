package change

import "fmt"

type RecommendedPolicy struct {
	File   PolicyFile
	Policy Policy
}

func RecommendedPolicies() []RecommendedPolicy {
	policies := []RecommendedPolicy{}
	for _, recommended := range []struct {
		id   PolicyID
		text string
	}{
		{id: "assertions", text: "Every test asserts what the code must do: none asserts nothing or restates the implementation."},
		{id: "comments", text: "A comment says what the code cannot: no comment that restates the code."},
		{id: "dead-code", text: "No code, argument or setting is left unused."},
		{id: "errors", text: "Every error is handled or returned: none is ignored or only logged."},
		{id: "functions", text: "A function adds something its callers would otherwise write: no wrapper used in one place, and no function that only calls one level down."},
		{id: "overfitting", text: "Code solves the problem, not the test: no hard-coded value or branch for a test's case."},
		{id: "pull-requests", text: "A pull request is one task, kept small: what can merge on its own is a pull request of its own."},
		{id: "reuse", text: "What the project or its dependencies already do is used, not written again."},
		{id: "scope", text: "A change does the task and nothing else: no refactoring or reformatting on the way."},
		{id: "tests", text: "Code and tests are two sides of one thing. Tests are as many small tests\nas possible.\n- Code with side effects is tested by medium or larger tests, written knowing their cost\n- DAMP over DRY\n- Arrange-Act-Assert"},
	} {
		policies = append(policies, RecommendedPolicy{
			File:   PolicyFile{Name: string(recommended.id), Content: []byte(fmt.Sprintf("review = true\ntext = \"%s\"\n", tomlBasicString.Replace(recommended.text)))},
			Policy: Policy{ID: recommended.id, Text: recommended.text, Example: NoExample{}, Review: true},
		})
	}
	return policies
}
