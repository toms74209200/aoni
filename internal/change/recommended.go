package change

import (
	"bytes"
	"maps"
	"slices"

	"github.com/BurntSushi/toml"
)

var recommendedPolicies = map[string]string{
	"tests": `Code and tests are two sides of one thing. Tests are as many small tests
as possible.
- Code with side effects is tested by medium or larger tests, written knowing their cost
- DAMP over DRY
- Arrange-Act-Assert`,
	"functions":     "A function adds something its callers would otherwise write: no wrapper used in one place, and no function that only calls one level down.",
	"comments":      "A comment says what the code cannot: no comment that restates the code.",
	"errors":        "Every error is handled or returned: none is ignored or only logged.",
	"scope":         "A change does the task and nothing else: no refactoring or reformatting on the way.",
	"reuse":         "What the project or its dependencies already do is used, not written again.",
	"assertions":    "Every test asserts what the code must do: none asserts nothing or restates the implementation.",
	"overfitting":   "Code solves the problem, not the test: no hard-coded value or branch for a test's case.",
	"dead-code":     "No code, argument or setting is left unused.",
	"pull-requests": "A pull request is one task, kept small: what can merge on its own is a pull request of its own.",
}

func RecommendedPolicies() ([]PolicyFile, error) {
	type policyFile struct {
		Review bool   `toml:"review"`
		Text   string `toml:"text"`
	}
	files := []PolicyFile{}
	for _, id := range slices.Sorted(maps.Keys(recommendedPolicies)) {
		var data bytes.Buffer
		if err := toml.NewEncoder(&data).Encode(policyFile{Review: true, Text: recommendedPolicies[id]}); err != nil {
			return nil, err
		}
		files = append(files, PolicyFile{Name: id, Content: data.Bytes()})
	}
	return files, nil
}
