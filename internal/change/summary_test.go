//go:build small

package change

import "testing"

func TestSummary(t *testing.T) {
	tests := []struct {
		name     string
		decided  Decided
		approval Approval
		want     string
	}{
		{name: "when Summary with the decisions and an approval by the human then returns a code block of the note of Scoping and the note of the approval", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n```"},
		{name: "when Summary with why and why_not then returns them in the note of Scoping after commit_plan", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Reasoned("y"), WhyNot: Reasoned("n"), Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\nwhy: y\nwhy_not: n\n\nApproval\ntree: t\nby: human\n```"},
		{name: "when Summary with an answered question then returns its note of Asking between the notes of Scoping and the approval", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Answers: []DecidedAnswer{{Question: Question{Decision: "q", Alternatives: "o", Tradeoffs: "t"}, Answer: "x"}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nAsking\ndecision: q\nalternatives: o\ntradeoffs: t\nanswer: x\n\nApproval\ntree: t\nby: human\n```"},
		{name: "when Summary with directions then returns no note of them", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}, Directions: []Direction{{Answer: Answer{Answer: "x"}, Choice: Redirect{}}, {Answer: Answer{Answer: "y"}, Choice: Rescope{}}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n```"},
		{name: "when Summary with an approval by the rules naming none then returns the note of the approval by the rule without rules", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByRule{}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: rule\n```"},
		{name: "when Summary with an approval by the rules naming them then returns the note of the approval with a line of rules each after by", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByRule{Rules: []string{"dependency-updates", "lock-files"}}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: rule\nrules: dependency-updates\nrules: lock-files\n```"},
		{name: "when Summary with an approval of an unknown approver then returns the note of the approval with no line by", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByUnknown{}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\n```"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Summary(tt.decided, tt.approval)

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSummaryFence(t *testing.T) {
	tests := []struct {
		name     string
		decided  Decided
		approval Approval
		want     string
	}{
		{name: "when Summary with no backtick in the notes then returns a fence of three", decided: Decided{Decisions: Decisions{Scope: "s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "```\nScoping\nscope: s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n```"},
		{name: "when Summary with a run of two backticks then returns a fence of three", decided: Decided{Decisions: Decisions{Scope: "``s``", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "```\nScoping\nscope: ``s``\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n```"},
		{name: "when Summary with a run of three backticks then returns a fence of four", decided: Decided{Decisions: Decisions{Scope: "```s", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "````\nScoping\nscope: ```s\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n````"},
		{name: "when Summary with a run of four before a run of one then returns a fence of five", decided: Decided{Decisions: Decisions{Scope: "````s`", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "`````\nScoping\nscope: ````s`\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n`````"},
		{name: "when Summary with a run of four at the end of a line then returns a fence of five", decided: Decided{Decisions: Decisions{Scope: "s````", DoneWhen: []Word{"d"}, Approach: "a", CommitPlan: []Word{"c"}, Why: Unreasoned{}, WhyNot: Unreasoned{}, Skip: Unskipped{}}}, approval: Approval{Tree: "t", By: ApprovedByHuman{}}, want: "`````\nScoping\nscope: s````\ndone_when: d\napproach: a\ncommit_plan: c\n\nApproval\ntree: t\nby: human\n`````"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Summary(tt.decided, tt.approval)

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
