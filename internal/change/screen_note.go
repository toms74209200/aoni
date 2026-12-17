package change

import (
	"fmt"
	"strconv"
	"strings"
)

type AnsweredQuestion struct {
	Question Question
	Answer   Answer
}

type Noted struct {
	Decisions Decisions
	Answered  []AnsweredQuestion
	Findings  []Listed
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
	directions, err := entries("directions", facts.Directions())
	if err != nil {
		return Noted{}, err
	}
	chosen, err := choicesOf(directions, facts.Direction)
	if err != nil {
		return Noted{}, err
	}
	scope, err := scopeOf(facts.Decisions(), chosen, facts.Rescope)
	if err != nil {
		return Noted{}, err
	}
	noted := Noted{Answered: []AnsweredQuestion{}}
	switch s := scope.(type) {
	case Unscoped:
		return Noted{}, fmt.Errorf("the ledger is broken: it holds no decisions of Scoping for the review screen to show")
	case Scoped:
		noted.Decisions = s.Decisions
	}
	answers, err := entries("answers", facts.Answers())
	if err != nil {
		return Noted{}, err
	}
	for index := range OpenQuestion(answers) {
		asked, err := present(fmt.Sprintf("question %d", index), question(index))
		if err != nil {
			return Noted{}, err
		}
		parsedQuestion, err := ParseQuestion(asked)
		if err != nil {
			return Noted{}, fmt.Errorf("the ledger is broken: the question %d: %w", index, err)
		}
		given, err := present(fmt.Sprintf("answer %d", index), answer(index))
		if err != nil {
			return Noted{}, err
		}
		parsedAnswer, err := ParseAnswer(given)
		if err != nil {
			return Noted{}, fmt.Errorf("the ledger is broken: the answer %d: %w", index, err)
		}
		noted.Answered = append(noted.Answered, AnsweredQuestion{Question: parsedQuestion, Answer: parsedAnswer})
	}
	_, latest, _, err := verdicts(facts.Reviews(), facts.Review, facts.Resolutions, facts.Resolution, facts.Dispute, func(ReviewIndex, Saw) (Verdict, error) {
		return Unreviewed{}, nil
	})
	if err != nil {
		return Noted{}, err
	}
	noted.Findings = latest.Listing()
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

func NoteBodies(noted Noted) ([]string, error) {
	doneWhen := []string{}
	for _, item := range noted.Decisions.DoneWhen {
		doneWhen = append(doneWhen, string(item))
	}
	commitPlan := []string{}
	for _, item := range noted.Decisions.CommitPlan {
		commitPlan = append(commitPlan, string(item))
	}
	scoping := []noteField{
		{key: "scope", items: []string{string(noted.Decisions.Scope)}},
		{key: "done_when", items: doneWhen},
		{key: "approach", items: []string{string(noted.Decisions.Approach)}},
		{key: "commit_plan", items: commitPlan},
	}
	switch noted.Decisions.Skip.(type) {
	case Skipped:
		scoping = append(scoping, noteField{key: skipKey, items: []string{"true"}})
	case Unskipped:
	}
	bodies := []string{noteBody("Scoping", scoping...)}
	for _, asked := range noted.Answered {
		bodies = append(bodies, noteBody("Asking",
			noteField{key: "decision", items: []string{string(asked.Question.Decision)}},
			noteField{key: "alternatives", items: []string{string(asked.Question.Alternatives)}},
			noteField{key: "tradeoffs", items: []string{string(asked.Question.Tradeoffs)}},
			noteField{key: "answer", items: []string{string(asked.Answer.Answer)}},
		))
	}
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
