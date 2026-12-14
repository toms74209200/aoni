package change

import (
	"errors"
	"fmt"
)

type Exited struct {
	Code   int
	Output []byte
}

//sumtype:decl
type Outcome interface {
	Fail(error) Outcome
	Misbehave(error) Outcome
	outcome()
}

type Passed struct{}

type Failed struct {
	Err error
}

type Misbehaved struct {
	Err error
}

func (Passed) outcome()     {}
func (Failed) outcome()     {}
func (Misbehaved) outcome() {}

func (Passed) Fail(err error) Outcome {
	return Failed{Err: err}
}

func (f Failed) Fail(err error) Outcome {
	return Failed{Err: errors.Join(f.Err, err)}
}

func (m Misbehaved) Fail(err error) Outcome {
	return Misbehaved{Err: errors.Join(m.Err, err)}
}

func (Passed) Misbehave(err error) Outcome {
	return Misbehaved{Err: err}
}

func (f Failed) Misbehave(err error) Outcome {
	return Misbehaved{Err: errors.Join(f.Err, err)}
}

func (m Misbehaved) Misbehave(err error) Outcome {
	return Misbehaved{Err: errors.Join(m.Err, err)}
}

type Judged struct {
	Check  string
	Judge  Judge
	Exited Exited
}

func ParseRuns(judged []Judged) Outcome {
	outcome := Outcome(Passed{})
	for _, j := range judged {
		var exit Exit
		var failed, misbehaved error
		switch judge := j.Judge.(type) {
		case ByDefault:
			exit = Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}
			failed = fmt.Errorf("the check %q failed:\n%s", j.Check, j.Exited.Output)
			misbehaved = fmt.Errorf("the check %q exited %d, which is neither 0 nor 1, so it misbehaved:\n%s", j.Check, j.Exited.Code, j.Exited.Output)
		case ByExit:
			exit = judge.Exit
			failed = fmt.Errorf("the check %q exited %d, which the judge of the rule %q maps to task-failure, so it failed:\n%s", j.Check, j.Exited.Code, judge.Rule, j.Exited.Output)
			misbehaved = fmt.Errorf("the check %q exited %d, which the judge of the rule %q maps to workflow-failure, so it misbehaved:\n%s", j.Check, j.Exited.Code, judge.Rule, j.Exited.Output)
		case ByCommand:
			exit = judge.Exit
			failed = fmt.Errorf("the judge of the rule %q exited %d after the check %q, which it maps to task-failure, so the check failed:\n%s", judge.Rule, j.Exited.Code, j.Check, j.Exited.Output)
			misbehaved = fmt.Errorf("the judge of the rule %q exited %d after the check %q, which it maps to workflow-failure, so the judge misbehaved:\n%s", judge.Rule, j.Exited.Code, j.Check, j.Exited.Output)
		}
		judgment, mapped := exit.Codes[j.Exited.Code]
		if !mapped {
			judgment = exit.Other
		}
		switch judgment.(type) {
		case Passes, Applies, NotApplies, Charges:
		case TaskFailure:
			outcome = outcome.Fail(failed)
		case WorkflowFailure:
			outcome = outcome.Misbehave(misbehaved)
		}
	}
	return outcome
}
