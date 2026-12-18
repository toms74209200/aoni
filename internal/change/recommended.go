package change

import _ "embed"

var (
	//go:embed recommended/assertions.toml
	recommendedAssertions []byte
	//go:embed recommended/comments.toml
	recommendedComments []byte
	//go:embed recommended/dead-code.toml
	recommendedDeadCode []byte
	//go:embed recommended/errors.toml
	recommendedErrors []byte
	//go:embed recommended/functions.toml
	recommendedFunctions []byte
	//go:embed recommended/overfitting.toml
	recommendedOverfitting []byte
	//go:embed recommended/pull-requests.toml
	recommendedPullRequests []byte
	//go:embed recommended/reuse.toml
	recommendedReuse []byte
	//go:embed recommended/scope.toml
	recommendedScope []byte
	//go:embed recommended/tests.toml
	recommendedTests []byte
)

func RecommendedPolicies() []PolicyFile {
	return []PolicyFile{
		{Name: "assertions", Content: recommendedAssertions},
		{Name: "comments", Content: recommendedComments},
		{Name: "dead-code", Content: recommendedDeadCode},
		{Name: "errors", Content: recommendedErrors},
		{Name: "functions", Content: recommendedFunctions},
		{Name: "overfitting", Content: recommendedOverfitting},
		{Name: "pull-requests", Content: recommendedPullRequests},
		{Name: "reuse", Content: recommendedReuse},
		{Name: "scope", Content: recommendedScope},
		{Name: "tests", Content: recommendedTests},
	}
}
