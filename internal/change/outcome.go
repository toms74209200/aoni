package change

import (
	"errors"
	"fmt"
	"syscall"
	"time"
)

type Exited struct {
	Code    int
	Output  []byte
	Started time.Time
	Took    time.Duration
	end     ShellEnd
}

//sumtype:decl
type ShellEnd interface {
	shellEnd()
}

type ShellExited struct {
	Code int `json:"exit"`
}

type ShellKilled struct {
	Signal syscall.Signal `json:"signal"`
}

func (ShellExited) shellEnd() {}
func (ShellKilled) shellEnd() {}

func ParseExited(status syscall.WaitStatus, output []byte, started time.Time, took time.Duration) Exited {
	if status.Signaled() {
		return Exited{Code: status.ExitStatus(), Output: output, Started: started, Took: took, end: ShellKilled{Signal: status.Signal()}}
	}
	return Exited{Code: status.ExitStatus(), Output: output, Started: started, Took: took, end: ShellExited{Code: status.ExitStatus()}}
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

type UnwrittenJudged struct {
	Check string
	Rule  string
	File  string
}

func (DefaultJudged) judged()   {}
func (ExitJudged) judged()      {}
func (CommandJudged) judged()   {}
func (UnwrittenJudged) judged() {}
func (SkippedCheck) judged()    {}

func ParseRuns(judged []Judged) Outcome {
	outcome := Outcome(Passed{})
	for _, judging := range judged {
		var exit Exit
		var code int
		var failed, misbehaved error
		switch j := judging.(type) {
		case DefaultJudged:
			exit = ByDefault{}.exit()
			code = j.Exited.Code
			failed = fmt.Errorf("the check %q failed:\n%s\nwarning: no rule is set for the check %q", j.Check, j.Exited.Output, j.Check)
			misbehaved = fmt.Errorf("the check %q exited %d, which is neither 0 nor 1, so it misbehaved:\n%s\nwarning: no rule is set for the check %q", j.Check, j.Exited.Code, j.Exited.Output, j.Check)
		case ExitJudged:
			exit = j.Judge.exit()
			code = j.Exited.Code
			failed = fmt.Errorf("the check %q exited %d, which the judge of the rule %q maps to task-failure, so it failed:\n%s", j.Check, j.Exited.Code, j.Judge.Rule, j.Exited.Output)
			misbehaved = fmt.Errorf("the check %q exited %d, which the judge of the rule %q maps to workflow-failure, so it misbehaved:\n%s", j.Check, j.Exited.Code, j.Judge.Rule, j.Exited.Output)
		case CommandJudged:
			exit = j.Judge.exit()
			code = j.Verdict.Code
			failed = fmt.Errorf("the judge of the rule %q exited %d after the check %q, which it maps to task-failure, so the check failed:\n%s", j.Judge.Rule, j.Verdict.Code, j.Check, j.Verdict.Output)
			misbehaved = fmt.Errorf("the judge of the rule %q exited %d after the check %q, which it maps to workflow-failure, so the judge misbehaved:\n%s", j.Judge.Rule, j.Verdict.Code, j.Check, j.Verdict.Output)
		case UnwrittenJudged:
			exit = Exit{Other: WorkflowFailure{}}
			misbehaved = fmt.Errorf("the check %q did not write %q, the exceptions file of the rule %q, so the judgment of the rule is workflow-failure", j.Check, j.File, j.Rule)
		case SkippedCheck:
			exit = Exit{Other: TaskFailure{}}
			failed = fmt.Errorf("the check %q is skipped: the check %q failed", j.Check, j.Failed)
		}
		switch exit.judgment(code).(type) {
		case Passes, Applies, NotApplies, Charges:
		case TaskFailure:
			outcome = outcome.Fail(failed)
		case WorkflowFailure:
			outcome = outcome.Misbehave(misbehaved)
		}
	}
	return outcome
}
