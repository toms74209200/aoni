package change

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Reviewing struct {
	Review       AgentReview
	Branch       string
	Policies     []string
	Requirements map[string]any
	Change       Span
}

type Severity struct {
	Severity string   `json:"severity"`
	Fields   []string `json:"fields"`
	meaning  string
}

func ParseReviewing(review AgentReview, branch string, created Known, root func() (string, error), readPolicies func(string) ([]PolicyFile, error), readSettings func(string) ([]byte, error), treeOf func(Hash) (string, error), headTree func() (string, error)) (Reviewing, error) {
	dir, err := root()
	if err != nil {
		return Reviewing{}, fmt.Errorf("cannot find the root of the repository: %w", err)
	}
	files, err := readPolicies(dir)
	if err != nil {
		return Reviewing{}, fmt.Errorf("cannot read the policies: %w", err)
	}
	policies, err := ParsePolicies(files)
	if err != nil {
		return Reviewing{}, err
	}
	marked := []string{}
	for _, policy := range policies {
		if policy.Review {
			marked = append(marked, string(policy.ID))
		}
	}
	content, err := readSettings(dir)
	if err != nil {
		return Reviewing{}, fmt.Errorf("cannot read .shampoo/settings.toml: %w", err)
	}
	settings, err := ParseSettings(content)
	if err != nil {
		return Reviewing{}, err
	}
	ends, err := ParseEnds(created, treeOf, headTree)
	if err != nil {
		return Reviewing{}, err
	}
	return Reviewing{Review: review, Branch: branch, Policies: marked, Requirements: settings.Requirements, Change: review.Latest.Span(ends.Created, ends.Head)}, nil
}

func (r Reviewing) MarshalJSON() ([]byte, error) {
	findings := r.Review.Latest.Listing()
	severities := []Severity{
		{Severity: "must", Fields: []string{"policy", "at", "evidence", "fix"}, meaning: "the change breaks a policy. `at` lists where in the change: lines of a file, {\"file\": \"<path>\", \"line\": <n>} (with \"side\": \"old\" for a removed line), or commits, {\"commit\": \"<sha>\"} (with \"body-line\": <n> for a line of its body). What lies outside the change is not a must finding, unless the change causes it: then `caused_by` lists the locations in the change that cause it, like those of `at`"},
		{Severity: "task", Fields: []string{"title", "cases"}, meaning: "a case outside what makes the task done"},
		{Severity: "imo", Fields: []string{"alternative", "tradeoff"}, meaning: "another design"},
		{Severity: "nit", Fields: []string{"fix"}, meaning: "wording or layout"},
	}
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "Review the change on branch %s against the policies %s, each held in .shampoo/policies/<id>.toml.\n\nThe change to review is `git diff %s %s`.", r.Branch, strings.Join(r.Policies, ", "), r.Change.From, r.Change.To)
	switch r.Review.Latest.(type) {
	case FirstRound:
	case ReviewRecord:
		previous, err := json.Marshal(findings)
		if err != nil {
			return nil, fmt.Errorf("the findings of the latest review cannot be listed: %w", err)
		}
		fmt.Fprintf(&prompt, " It is the change since the latest review, whose findings follow: review whether its must findings are fixed, and what the change does. A must finding at a line this change does not touch was there to find in the latest review. Record a must finding of the latest review that is left unfixed again, with \"repeats\": <its id>. A must finding with a \"dispute\" was disputed by the agent that did the work: read its reason against the policy, then keep the finding by recording it again with \"repeats\": <its id>, or withdraw it by leaving it out. A must finding with \"kept\": true was kept after its dispute already: the agent does not dispute it again, so record it again with \"repeats\": <its id> while it is left unfixed.\n\nThe latest review's findings: %s", previous)
	}
	prompt.WriteString("\n\nGive each finding one of these severities, with exactly its fields:\n")
	for _, severity := range severities {
		fmt.Fprintf(&prompt, "- %s (%s): %s\n", severity.Severity, strings.Join(severity.Fields, ", "), severity.meaning)
	}
	prompt.WriteString("\nRecord all the findings at once yourself, `{\"findings\": []}` when nothing is found: `echo '{\"findings\": [{\"severity\": \"...\", ...}]}' | aoni review`. When it rejects them, fix what it names and record them again. Do not hand the findings to the agent that launched you.\n")
	return json.Marshal(struct {
		State        AgentReview    `json:"state"`
		Action       Action         `json:"action"`
		Findings     []Listed       `json:"findings"`
		Branch       string         `json:"branch"`
		Policies     []string       `json:"policies"`
		Severities   []Severity     `json:"severities"`
		Requirements map[string]any `json:"requirements,omitempty"`
		Change       Span           `json:"change"`
		Prompt       string         `json:"prompt"`
	}{State: r.Review, Action: ToReview{}, Findings: findings, Branch: r.Branch, Policies: r.Policies, Severities: severities, Requirements: r.Requirements, Change: r.Change, Prompt: prompt.String()})
}
