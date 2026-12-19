package change

import (
	"fmt"
	"strconv"
	"strings"
)

type Noted struct {
	Decided
	Findings []Listed
}

//sumtype:decl
type NotesPlace interface {
	notesPlace()
}

type NotesOn struct {
	File string
	Side Side
}

type NotesUnplaced struct{}

func (NotesOn) notesPlace()       {}
func (NotesUnplaced) notesPlace() {}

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

func NoteBodies(noted Noted) ([]string, error) {
	bodies := decisionBodies(noted.Decided)
	for _, listed := range noted.Findings {
		var settled string
		switch s := listed.Standing.(type) {
		case Accepted, Declined:
			settled = s.String()
		case Unresolved:
			return nil, fmt.Errorf("the finding %d of the review is not settled, so the change is not in HumanReview", listed.ID)
		}
		heading := fmt.Sprintf("AgentReview %s, %s", listed.Finding.Severity(), settled)
		switch f := listed.Finding.(type) {
		case Task:
			cases := []string{}
			for _, item := range f.Cases {
				cases = append(cases, string(item))
			}
			bodies = append(bodies, noteBody(heading, noteField{key: "title", items: []string{string(f.Title)}}, noteField{key: "cases", items: cases}))
		case Imo:
			bodies = append(bodies, noteBody(heading, noteField{key: "alternative", items: []string{string(f.Alternative)}}, noteField{key: "tradeoff", items: []string{string(f.Tradeoff)}}))
		case Nit:
			bodies = append(bodies, noteBody(heading, noteField{key: "fix", items: []string{string(f.Fix)}}))
		case ListedMust:
			return nil, fmt.Errorf("the finding %d of the review is a must finding, so the change is not in HumanReview", listed.ID)
		}
	}
	return bodies, nil
}

type numstatCounts struct {
	path    string
	added   uint64
	removed uint64
}

func ParseNotesPlace(numstat string) (NotesPlace, error) {
	counts := []numstatCounts{}
	fields := []string{}
	if numstat != "" {
		fields = strings.Split(strings.TrimSuffix(numstat, "\x00"), "\x00")
	}
	for len(fields) > 0 {
		record := fields[0]
		fields = fields[1:]
		added, rest, _ := strings.Cut(record, "\t")
		removed, path, found := strings.Cut(rest, "\t")
		if !found {
			return nil, fmt.Errorf("the record %q of git diff --numstat names no file", record)
		}
		if path == "" {
			if len(fields) < 2 || fields[0] == "" || fields[1] == "" {
				return nil, fmt.Errorf("the rename record %q of git diff --numstat names no old and new path", record)
			}
			path = fields[1]
			fields = fields[2:]
		}
		if added == "-" {
			continue
		}
		addedLines, err := strconv.ParseUint(added, 10, 31)
		if err != nil {
			return nil, fmt.Errorf("the record %q of git diff --numstat counts no added lines: %w", record, err)
		}
		removedLines, err := strconv.ParseUint(removed, 10, 31)
		if err != nil {
			return nil, fmt.Errorf("the record %q of git diff --numstat counts no removed lines: %w", record, err)
		}
		counts = append(counts, numstatCounts{path: path, added: addedLines, removed: removedLines})
	}
	for _, c := range counts {
		if c.added > 0 {
			return NotesOn{File: c.path, Side: NewSide{}}, nil
		}
	}
	for _, c := range counts {
		if c.removed > 0 {
			return NotesOn{File: c.path, Side: OldSide{}}, nil
		}
	}
	return NotesUnplaced{}, nil
}

func NoteComments(place NotesPlace, bodies []string) []ScreenComment {
	notes := []ScreenComment{}
	switch p := place.(type) {
	case NotesOn:
		for _, body := range bodies {
			notes = append(notes, ScreenComment{Type: "thread", FilePath: p.File, Position: ScreenPosition{Side: p.Side, Start: 1, End: 1}, Body: body, Author: "aoni"})
		}
	case NotesUnplaced:
	}
	return notes
}

func NotesAside(place NotesPlace, bodies []string) []string {
	aside := []string{}
	switch place.(type) {
	case NotesOn:
	case NotesUnplaced:
		aside = append(aside, "the notes are not in the review screen, because the change adds and removes no line; here they are as the screen would show them, for the human:")
		for _, body := range bodies {
			aside = append(aside, "", body)
		}
	}
	return aside
}
