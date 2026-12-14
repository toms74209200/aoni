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

//sumtype:decl
type Judged interface{ judged() }

type DefaultJudged struct {
	Check  string
	Exited Exited
}

type ExitJudged struct {
	Check  string
	Judge  ByExit
	Exited Exited
}

type CommandJudged struct {
	Check   string
	Judge   ByCommand
	Verdict Exited
}

func (DefaultJudged) judged() {}
func (ExitJudged) judged()    {}
func (CommandJudged) judged() {}

func ParseRuns(judged []Judged) Outcome {
	outcome := Outcome(Passed{})
	for _, judging := range judged {
		var exit Exit
		var code int
		var failed, misbehaved error
		switch j := judging.(type) {
		case DefaultJudged:
			exit = Exit{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}
			code = j.Exited.Code
			failed = fmt.Errorf("the check %q failed:\n%s", j.Check, j.Exited.Output)
			misbehaved = fmt.Errorf("the check %q exited %d, which is neither 0 nor 1, so it misbehaved:\n%s", j.Check, j.Exited.Code, j.Exited.Output)
		case ExitJudged:
			exit = j.Judge.Exit
			code = j.Exited.Code
			failed = fmt.Errorf("the check %q exited %d, which the judge of the rule %q maps to task-failure, so it failed:\n%s", j.Check, j.Exited.Code, j.Judge.Rule, j.Exited.Output)
			misbehaved = fmt.Errorf("the check %q exited %d, which the judge of the rule %q maps to workflow-failure, so it misbehaved:\n%s", j.Check, j.Exited.Code, j.Judge.Rule, j.Exited.Output)
		case CommandJudged:
			exit = j.Judge.Exit
			code = j.Verdict.Code
			failed = fmt.Errorf("the judge of the rule %q exited %d after the check %q, which it maps to task-failure, so the check failed:\n%s", j.Judge.Rule, j.Verdict.Code, j.Check, j.Verdict.Output)
			misbehaved = fmt.Errorf("the judge of the rule %q exited %d after the check %q, which it maps to workflow-failure, so the judge misbehaved:\n%s", j.Judge.Rule, j.Verdict.Code, j.Check, j.Verdict.Output)
		}
		judgment, mapped := exit.Codes[code]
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
