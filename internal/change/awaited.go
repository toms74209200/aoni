package change

import (
	"strconv"
	"strings"
)

type Reopening struct {
	Number PullRequestNumber
}

//sumtype:decl
type Awaited interface {
	awaited()
	Naming() string
}

func (ChecksPending) awaited()     {}
func (AwaitingReviewers) awaited() {}
func (MergeUnknown) awaited()      {}
func (Reopening) awaited()         {}

func (c ChecksPending) Naming() string {
	names := make([]string, 0, 1+len(c.Rest))
	for _, name := range append([]WorkflowName{c.First}, c.Rest...) {
		names = append(names, string(name))
	}
	return "the expected workflows that have not completed: " + strings.Join(names, ", ")
}

func (r AwaitingReviewers) Naming() string {
	return "the reviewers who have not approved the head: " + strings.Join(append([]string{r.First}, r.Rest...), ", ")
}

func (MergeUnknown) Naming() string {
	return "GitHub to find whether the pull request conflicts"
}

func (r Reopening) Naming() string {
	return "the pull request " + strconv.Itoa(int(r.Number)) + ", closed without merge, to be reopened"
}
