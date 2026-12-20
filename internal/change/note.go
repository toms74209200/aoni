package change

import (
	"fmt"
	"strings"
)

type Noted struct {
	Decided
	Findings []Listed
}

func ParseNoted(facts Facts, question func(OpenQuestion) LedgerRead, answer func(OpenQuestion) LedgerRead) (Noted, error) {
	decided, err := ParseDecided(facts, question, answer)
	if err != nil {
		return Noted{}, err
	}
	noted := Noted{Decided: decided}
	read, err := reviewRecords(facts.Reviews(), facts.Review, facts.Resolutions, facts.Resolution, facts.Dispute)
	if err != nil {
		return Noted{}, err
	}
	noted.Findings = read.Latest().Listing()
	return noted, nil
}

type noteField struct {
	key   string
	items []string
}

func noteBody(heading string, fields ...noteField) string {
	lines := []string{heading}
	for _, f := range fields {
		for _, item := range f.items {
			lines = append(lines, fmt.Sprintf("%s: %s", f.key, item))
		}
	}
	return strings.Join(lines, "\n")
}

func decisionBodies(decided Decided) []string {
	doneWhen := []string{}
	for _, item := range decided.DoneWhen {
		doneWhen = append(doneWhen, string(item))
	}
	commitPlan := []string{}
	for _, item := range decided.CommitPlan {
		commitPlan = append(commitPlan, string(item))
	}
	scoping := []noteField{
		{key: "scope", items: []string{string(decided.Scope)}},
		{key: "done_when", items: doneWhen},
		{key: "approach", items: []string{string(decided.Approach)}},
		{key: "commit_plan", items: commitPlan},
	}
	for _, given := range []struct {
		key    string
		reason Reason
	}{{key: "why", reason: decided.Why}, {key: "why_not", reason: decided.WhyNot}} {
		switch r := given.reason.(type) {
		case Reasoned:
			scoping = append(scoping, noteField{key: given.key, items: []string{string(r)}})
		case Unreasoned:
		}
	}
	switch decided.Skip.(type) {
	case Skipped:
		scoping = append(scoping, noteField{key: skipKey, items: []string{"true"}})
	case Unskipped:
	}
	bodies := []string{noteBody("Scoping", scoping...)}
	for _, asked := range decided.Answers {
		bodies = append(bodies, noteBody("Asking",
			noteField{key: "decision", items: []string{string(asked.Decision)}},
			noteField{key: "alternatives", items: []string{string(asked.Alternatives)}},
			noteField{key: "tradeoffs", items: []string{string(asked.Tradeoffs)}},
			noteField{key: "answer", items: []string{string(asked.Answer)}},
		))
	}
	return bodies
}
