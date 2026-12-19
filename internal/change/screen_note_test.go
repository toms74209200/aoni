//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseNoted(t *testing.T) {
	tests := []struct {
		name        string
		decisions   LedgerRead
		directions  []LedgerRead
		rescoped    map[NextDirection]LedgerRead
		answered    Count
		questions   []LedgerRead
		answers     []LedgerRead
		reviews     []LedgerRead
		resolutions map[ReviewIndex][]LedgerRead
		want        Noted
		wantErr     string
	}{
		{name: "when ParseNoted with the decisions and no question or review then returns the decisions alone", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, want: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, Findings: []Listed{}}, wantErr: `<nil>`},
		{name: "when ParseNoted with the decisions of a rescope then returns them in place of those agreed first", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, directions: []LedgerRead{Present{Content: []byte(`{"answer":"a","choice":"rescope"}`)}}, rescoped: map[NextDirection]LedgerRead{0: Present{Content: []byte(`{"scope":"t","done_when":["e"],"approach":"b","commit_plan":["f"],"skip_human_review":true}`)}}, answered: Counted{}, want: Noted{Decided: Decided{Decisions: Decisions{Scope: "t", DoneWhen: []Word{"e"}, Approach: "b", CommitPlan: []Word{"f"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Skipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{{Answer: Answer{Answer: "a"}, Choice: Rescope{}}}}, Findings: []Listed{}}, wantErr: `<nil>`},
		{name: "when ParseNoted with two questions answered then returns them in the order asked", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 2}, questions: []LedgerRead{Present{Content: []byte(`{"decision":"d1","alternatives":"a1","tradeoffs":"t1"}`)}, Present{Content: []byte(`{"decision":"d2","alternatives":"a2","tradeoffs":"t2"}`)}}, answers: []LedgerRead{Present{Content: []byte(`{"answer":"x1"}`)}, Present{Content: []byte(`{"answer":"x2"}`)}}, want: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "d1", Alternatives: "a1", Tradeoffs: "t1"}, Answer: "x1"}, {Question: Question{Decision: "d2", Alternatives: "a2", Tradeoffs: "t2"}, Answer: "x2"}}, Directions: []Direction{}}, Findings: []Listed{}}, wantErr: `<nil>`},
		{name: "when ParseNoted with a review a later one replaced then returns the findings of the later one settled", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"file":"f","line":1}],"evidence":"e","fix":"x"}]}`)}, Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"n"}]}`)}}, resolutions: map[ReviewIndex][]LedgerRead{1: {Present{Content: []byte(`{"id":1,"resolution":"accepted"}`)}}}, want: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, Findings: []Listed{{ID: 1, Finding: Nit{Fix: "n"}, Standing: Accepted{}}}}, wantErr: `<nil>`},
		{name: "when ParseNoted with no decisions then returns an error", decisions: Absent{}, answered: Counted{}, wantErr: `the ledger is broken: it holds no decisions of Scoping`},
		{name: "when ParseNoted with the decisions unreadable then returns an error", decisions: Unreadable{Err: errors.New("permission denied")}, answered: Counted{}, wantErr: `cannot read the ledger: permission denied`},
		{name: "when ParseNoted with the answers uncountable then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Uncountable{Err: errors.New("permission denied")}, wantErr: `cannot count the answers in the ledger: permission denied`},
		{name: "when ParseNoted with an answered question absent then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Absent{}}, wantErr: `the ledger is broken: it holds no question 0`},
		{name: "when ParseNoted with a question not in its shape then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Present{Content: []byte(`{}`)}}, wantErr: `the ledger is broken: the question 0: the question lacks "alternatives"`},
		{name: "when ParseNoted with an answer unreadable then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Present{Content: []byte(`{"decision":"d","alternatives":"a","tradeoffs":"t"}`)}}, answers: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, wantErr: `cannot read the answer 0 in the ledger: permission denied`},
		{name: "when ParseNoted with an answer not in its shape then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{Entries: 1}, questions: []LedgerRead{Present{Content: []byte(`{"decision":"d","alternatives":"a","tradeoffs":"t"}`)}}, answers: []LedgerRead{Present{Content: []byte(`{}`)}}, wantErr: `the ledger is broken: the answer 0: the answer lacks "answer"`},
		{name: "when ParseNoted with a review not in its shape then returns an error", decisions: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, reviews: []LedgerRead{Present{Content: []byte(`{}`)}}, wantErr: `the ledger is broken: the review 0: the review lacks "findings"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := Facts{
				Decisions: func() LedgerRead { return tt.decisions },
				Directions: func() Count {
					return Counted{Entries: len(tt.directions)}
				},
				Direction: func(index NextDirection) LedgerRead {
					return tt.directions[index]
				},
				Rescope: func(index NextDirection) LedgerRead {
					return tt.rescoped[index]
				},
				Answers: func() Count { return tt.answered },
				Reviews: func() Count {
					return Counted{Entries: len(tt.reviews)}
				},
				Review: func(index ReviewIndex) LedgerRead {
					return tt.reviews[index]
				},
				Resolutions: func(index ReviewIndex) Count {
					return Counted{Entries: len(tt.resolutions[index])}
				},
				Resolution: func(review ReviewIndex, index ResolutionIndex) LedgerRead {
					return tt.resolutions[review][index]
				},
				Dispute: func(ReviewIndex, FindingID) LedgerRead {
					return Absent{}
				},
			}

			got, err := ParseNoted(facts, func(index OpenQuestion) LedgerRead {
				return tt.questions[index]
			}, func(index OpenQuestion) LedgerRead {
				return tt.answers[index]
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestNoteBodies(t *testing.T) {
	tests := []struct {
		name    string
		noted   Noted
		want    []string
		wantErr string
	}{
		{name: "when NoteBodies with the decisions alone then returns the note of Scoping with a line for each item of a list", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d1", "d2"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, want: []string{"Scoping\nscope: s\ndone_when: d1\ndone_when: d2\napproach: a\ncommit_plan: c"}, wantErr: `<nil>`},
		{name: "when NoteBodies with why and why_not then returns the note of Scoping with them after commit_plan", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Reasoned("y"), WhyNot: Reasoned("n"), Skip: Skipped{}}}}, want: []string{"Scoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\nwhy: y\nwhy_not: n\nskip_human_review: true"}, wantErr: `<nil>`},
		{name: "when NoteBodies with why_not alone then returns the note of Scoping with no line why", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Reasoned("n"), Skip: Unskipped{}}}}, want: []string{"Scoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\nwhy_not: n"}, wantErr: `<nil>`},
		{name: "when NoteBodies with decisions that skip human review then returns the note of Scoping with the skip", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Skipped{}}}}, want: []string{"Scoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\nskip_human_review: true"}, wantErr: `<nil>`},
		{name: "when NoteBodies with directions then returns the note of Scoping without them", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Directions: []Direction{{Answer: Answer{Answer: "x"}, Choice: Redirect{}}, {Answer: Answer{Answer: "y"}, Choice: Rescope{}}}}}, want: []string{"Scoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c"}, wantErr: `<nil>`},
		{name: "when NoteBodies with an answered question then returns its note of Asking after the note of Scoping", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d1", "d2"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "q", Alternatives: "o", Tradeoffs: "t"}, Answer: "x"}}}}, want: []string{"Scoping\nscope: s\ndone_when: d1\ndone_when: d2\napproach: a\ncommit_plan: c", "Asking\ndecision: q\nalternatives: o\ntradeoffs: t\nanswer: x"}, wantErr: `<nil>`},
		{name: "when NoteBodies with a task, an imo and a nit finding settled then returns a note of each with its settlement and fields", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d1", "d2"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, Findings: []Listed{{ID: 1, Finding: Task{Title: "t", Cases: []Word{"c1", "c2"}}, Standing: Accepted{}}, {ID: 2, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Declined{}}, {ID: 3, Finding: Nit{Fix: "f"}, Standing: Accepted{}}}}, want: []string{"Scoping\nscope: s\ndone_when: d1\ndone_when: d2\napproach: a\ncommit_plan: c", "AgentReview task, accepted\ntitle: t\ncases: c1\ncases: c2", "AgentReview imo, declined\nalternative: a\ntradeoff: t", "AgentReview nit, accepted\nfix: f"}, wantErr: `<nil>`},
		{name: "when NoteBodies with a finding unsettled then returns an error", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d1", "d2"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, Findings: []Listed{{ID: 2, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}, wantErr: `the finding 2 of the review is not settled, so the change is not in HumanReview`},
		{name: "when NoteBodies with a must finding then returns an error", noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d1", "d2"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, Findings: []Listed{{ID: 1, Finding: ListedMust{Must: Must{Policy: "p", Repeats: RepeatsNothing{}}, Dispute: Undisputed{}}, Standing: Accepted{}}}}, wantErr: `the finding 1 of the review is a must finding, so the change is not in HumanReview`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NoteBodies(tt.noted)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseNotesPlace(t *testing.T) {
	tests := []struct {
		name    string
		numstat string
		want    NotesPlace
		wantErr string
	}{
		{name: "when ParseNotesPlace with files listed then returns line 1 of the new side of the first that has lines added", numstat: "0\t3\ta.txt\x00-\t-\tb.png\x002\t0\t.shampoo/settings.toml\x001\t0\tgreeting.txt\x00", want: NotesOn{File: ".shampoo/settings.toml", Side: NewSide{}}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with a path holding a tab then returns the whole path", numstat: "1\t0\ta\tb.txt\x00", want: NotesOn{File: "a\tb.txt", Side: NewSide{}}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with no file that has lines added then returns line 1 of the old side of the first that has lines removed", numstat: "-\t-\tb.png\x000\t0\tc.txt\x000\t3\ta.txt\x000\t2\td.txt\x00", want: NotesOn{File: "a.txt", Side: OldSide{}}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with a file that has lines added after one that has lines removed then returns line 1 of the new side of the first that has lines added", numstat: "0\t3\ta.txt\x001\t0\tb.txt\x00", want: NotesOn{File: "b.txt", Side: NewSide{}}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with no file that has lines added or removed then returns no place", numstat: "-\t-\tb.png\x000\t0\tc.txt\x00", want: NotesUnplaced{}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with no file then returns no place", numstat: "", want: NotesUnplaced{}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with a record of no path then returns an error", numstat: "1\t0\x00", want: nil, wantErr: `the record "1\t0" of git diff --numstat names no file`},
		{name: "when ParseNotesPlace with a file renamed with lines added then returns line 1 of the new side of its new path", numstat: "1\t0\t\x00greeting.txt\x00hello.txt\x00", want: NotesOn{File: "hello.txt", Side: NewSide{}}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with a file renamed with lines removed then returns line 1 of the old side of its new path", numstat: "0\t1\t\x00greeting.txt\x00hello.txt\x00", want: NotesOn{File: "hello.txt", Side: OldSide{}}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with a file only renamed then returns no place", numstat: "0\t0\t\x00greeting.txt\x00hello.txt\x00", want: NotesUnplaced{}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with a file only renamed before a file that has lines added then returns line 1 of the new side of the file that has lines added", numstat: "0\t0\t\x00greeting.txt\x00hello.txt\x001\t0\tworld.txt\x00", want: NotesOn{File: "world.txt", Side: NewSide{}}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with a binary file renamed before a file that has lines removed then returns line 1 of the old side of the file that has lines removed", numstat: "-\t-\t\x00a.png\x00b.png\x000\t2\tc.txt\x00", want: NotesOn{File: "c.txt", Side: OldSide{}}, wantErr: `<nil>`},
		{name: "when ParseNotesPlace with a rename record of no paths then returns an error", numstat: "1\t0\t\x00", want: nil, wantErr: `the rename record "1\t0\t" of git diff --numstat names no old and new path`},
		{name: "when ParseNotesPlace with a rename record of no new path then returns an error", numstat: "1\t0\t\x00greeting.txt\x00", want: nil, wantErr: `the rename record "1\t0\t" of git diff --numstat names no old and new path`},
		{name: "when ParseNotesPlace with a rename record of an empty new path then returns an error", numstat: "1\t0\t\x00greeting.txt\x00\x00", want: nil, wantErr: `the rename record "1\t0\t" of git diff --numstat names no old and new path`},
		{name: "when ParseNotesPlace with a rename record of an empty old path then returns an error", numstat: "1\t0\t\x00\x00hello.txt\x00", want: nil, wantErr: `the rename record "1\t0\t" of git diff --numstat names no old and new path`},
		{name: "when ParseNotesPlace with a record counting no added lines then returns an error", numstat: "x\t0\ta.txt\x00", want: nil, wantErr: `the record "x\t0\ta.txt" of git diff --numstat counts no added lines: strconv.ParseUint: parsing "x": invalid syntax`},
		{name: "when ParseNotesPlace with a record counting no removed lines then returns an error", numstat: "1\tx\ta.txt\x00", want: nil, wantErr: `the record "1\tx\ta.txt" of git diff --numstat counts no removed lines: strconv.ParseUint: parsing "x": invalid syntax`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseNotesPlace(tt.numstat)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestNoteComments(t *testing.T) {
	tests := []struct {
		name   string
		place  NotesPlace
		bodies []string
		want   []ScreenComment
	}{
		{name: "when NoteComments with a place on the new side then returns a thread of aoni on line 1 of the new side for each body in order", place: NotesOn{File: "f", Side: NewSide{}}, bodies: []string{"Scoping", "Asking"}, want: []ScreenComment{{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "Scoping", Author: "aoni"}, {Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "Asking", Author: "aoni"}}},
		{name: "when NoteComments with a place on the old side then returns a thread of aoni on line 1 of the old side for each body in order", place: NotesOn{File: "f", Side: OldSide{}}, bodies: []string{"Scoping", "Asking"}, want: []ScreenComment{{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: OldSide{}, Start: 1, End: 1}, Body: "Scoping", Author: "aoni"}, {Type: "thread", FilePath: "f", Position: ScreenPosition{Side: OldSide{}, Start: 1, End: 1}, Body: "Asking", Author: "aoni"}}},
		{name: "when NoteComments with no place then returns no comment", place: NotesUnplaced{}, bodies: []string{"Scoping"}, want: []ScreenComment{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NoteComments(tt.place, tt.bodies)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestNotesAside(t *testing.T) {
	tests := []struct {
		name   string
		place  NotesPlace
		bodies []string
		want   []string
	}{
		{name: "when NotesAside with a place then returns no line", place: NotesOn{File: "f", Side: OldSide{}}, bodies: []string{"Scoping"}, want: []string{}},
		{name: "when NotesAside with no place then returns why the notes are not in the screen followed by each body in order", place: NotesUnplaced{}, bodies: []string{"Scoping\nscope: s", "Asking"}, want: []string{"the notes are not in the review screen, because the change adds and removes no line; here they are as the screen would show them, for the human:", "", "Scoping\nscope: s", "", "Asking"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NotesAside(tt.place, tt.bodies)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
