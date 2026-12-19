//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseSummarized(t *testing.T) {
	tests := []struct {
		name     string
		reviews  []LedgerRead
		threads  map[ReviewIndex]map[ThreadID]LedgerRead
		said     map[ReviewIndex]map[ThreadID][]LedgerRead
		decided  LedgerRead
		answered Count
		approval Approval
		want     Summarized
		wantErr  string
	}{
		{name: "when ParseSummarized with threads in two reviews then returns those of the latest review with their entries in order", decided: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[]}`)}}, threads: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"old","at":{"file":"f","side":"new","start":1,"end":1}}`)}}, 1: {1: Present{Content: []byte(`{"answer":"c","at":{"file":"g","side":"old","start":2,"end":3}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{1: {1: {Present{Content: []byte(`{"stance":"push-back","grounds":"g","severity":"imo"}`)}, Present{Content: []byte(`{"answer":"r","choice":"resolve"}`)}}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{}, Directions: []Direction{}}, Findings: []Listed{}}, Threads: []RecordedThread{{Comment: Comment{Answer: "c", At: Position{File: "g", Side: OldSide{}, Start: 2, End: 3}}, Turns: []Turn{Reply{Stance: PushBack{}, Grounds: "g", Classification: Classification{Severity: ReadAsImo{}, ShiftRight: Unmarked{}}}, Resolve{Answer: "r", Choice: Resolving{}, Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, wantErr: `<nil>`},
		{name: "when ParseSummarized with no review then returns an error", decided: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, wantErr: `the ledger is broken: it holds an approval but no review`},
		{name: "when ParseSummarized with a thread of the latest review absent then returns an error", decided: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, threads: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Absent{}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, wantErr: `the ledger is broken: it holds no thread 1 of the review 0`},
		{name: "when ParseSummarized with an entry unreadable then returns an error", decided: Present{Content: []byte(`{"scope":"s","done_when":["d"],"approach":"a","commit_plan":["c"]}`)}, answered: Counted{}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, threads: map[ReviewIndex]map[ThreadID]LedgerRead{0: {1: Present{Content: []byte(`{"answer":"c","at":{"file":"g","side":"new","start":1,"end":1}}`)}}}, said: map[ReviewIndex]map[ThreadID][]LedgerRead{0: {1: {Unreadable{Err: errors.New("permission denied")}}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, wantErr: `cannot read the entry 0 of the thread 1 of the review 0 in the ledger: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := Facts{
				Decisions:   func() LedgerRead { return tt.decided },
				Directions:  func() Count { return tt.answered },
				Answers:     func() Count { return tt.answered },
				Reviews:     func() Count { return Counted{Entries: len(tt.reviews)} },
				Review:      func(index ReviewIndex) LedgerRead { return tt.reviews[index] },
				Resolutions: func(ReviewIndex) Count { return tt.answered },
				Dispute:     func(ReviewIndex, FindingID) LedgerRead { return Absent{} },
				Threads: func(index ReviewIndex) Count {
					return Counted{Entries: len(tt.threads[index])}
				},
				Thread: func(review ReviewIndex, id ThreadID) LedgerRead {
					return tt.threads[review][id]
				},
				Entries: func(review ReviewIndex, id ThreadID) Count {
					return Counted{Entries: len(tt.said[review][id])}
				},
				Entry: func(review ReviewIndex, id ThreadID, at EntryIndex) LedgerRead {
					return tt.said[review][id][at]
				},
			}

			got, err := ParseSummarized(facts, tt.approval, func(OpenQuestion) LedgerRead { return Absent{} }, func(OpenQuestion) LedgerRead { return Absent{} })

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSummary(t *testing.T) {
	tests := []struct {
		name       string
		summarized Summarized
		want       string
		wantErr    string
	}{
		{name: "when Summary with the decisions and an approval by the human then returns a code block of the note of Scoping and the note of the approval", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n```", wantErr: `<nil>`},
		{name: "when Summary with directions then returns no note of them", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Directions: []Direction{{Answer: Answer{Answer: "x"}, Choice: Redirect{}}, {Answer: Answer{Answer: "y"}, Choice: Rescope{}}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n```", wantErr: `<nil>`},
		{name: "when Summary with an approval by the rules naming none then returns the note of the approval by the rule without rules", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByRule{}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: rule\n```", wantErr: `<nil>`},
		{name: "when Summary with an approval by the rules naming them then returns the note of the approval with a line of rules each after by", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByRule{Rules: []string{"dependency-updates", "lock-files"}}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: rule\nrules: dependency-updates\nrules: lock-files\n```", wantErr: `<nil>`},
		{name: "when Summary with an approval of an unknown approver then returns the note of the approval with no line by", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByUnknown{}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\n```", wantErr: `<nil>`},
		{name: "when Summary with a thread then returns its note with its place and each entry with its classification", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Threads: []RecordedThread{{Comment: Comment{Answer: "c", At: Position{File: "f", Side: OldSide{}, Start: 2, End: 3}}, Turns: []Turn{ThreadAnswer{Answer: "w", Classification: Classification{Severity: Unread{}, ShiftRight: ShiftedRight{}}}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: NotShiftedRight{}}}, Resolve{Answer: "r", Choice: Resolving{}, Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nHumanReview\nfile: f\nside: old\nstart: 2\nend: 3\nanswer: c\nanswer: w\nshift-right: true\nstance: agree\ngrounds: g\nseverity: must\nshift-right: false\nanswer: r\nchoice: resolve\nseverity: nit\n\nApproval\ntree: t\nby: human\n```", wantErr: `<nil>`},
		{name: "when Summary with every part then returns the notes of Scoping, Asking, AgentReview, HumanReview and the approval in order", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "q", Alternatives: "o", Tradeoffs: "t"}, Answer: "x"}}}, Findings: []Listed{{ID: 1, Finding: Nit{Fix: "n"}, Standing: Accepted{}}}}, Threads: []RecordedThread{{Comment: Comment{Answer: "c1", At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}}, Turns: []Turn{}}, {Comment: Comment{Answer: "c2", At: Position{File: "f", Side: NewSide{}, Start: 4, End: 4}}, Turns: []Turn{}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nAsking\ndecision: q\nalternatives: o\ntradeoffs: t\nanswer: x\n\nAgentReview nit, accepted\nfix: n\n\nHumanReview\nfile: f\nside: new\nstart: 1\nend: 1\nanswer: c1\n\nHumanReview\nfile: f\nside: new\nstart: 4\nend: 4\nanswer: c2\n\nApproval\ntree: t\nby: human\n```", wantErr: `<nil>`},
		{name: "when Summary with a finding unsettled then returns an error", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, Findings: []Listed{{ID: 2, Finding: Nit{Fix: "n"}, Standing: Unresolved{}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, wantErr: `the finding 2 of the review is not settled, so the change is not in HumanReview`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Summary(tt.summarized)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSummaryFence(t *testing.T) {
	tests := []struct {
		name       string
		summarized Summarized
		want       string
	}{
		{name: "when Summary with no backtick in the notes then returns a fence of three", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n```"},
		{name: "when Summary with a run of two backticks then returns a fence of three", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "``s``", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "```\nScoping\nscope: ``s``\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n```"},
		{name: "when Summary with a run of three backticks then returns a fence of four", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "```s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "````\nScoping\nscope: ```s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n````"},
		{name: "when Summary with a run of four before a run of one then returns a fence of five", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "````s`", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "`````\nScoping\nscope: ````s`\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n`````"},
		{name: "when Summary with a run of four at the end of a line then returns a fence of five", summarized: Summarized{Noted: Noted{Decided: Decided{Decisions: Decisions{Scope: "s````", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}}, Approval: Approval{Tree: "t", By: ApprovedByHuman{}}}, want: "`````\nScoping\nscope: s````\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n`````"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Summary(tt.summarized)

			if got != tt.want || err != nil {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
