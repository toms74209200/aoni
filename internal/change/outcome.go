package change

import (
	"errors"
	"fmt"
	"maps"
)

type Exited struct {
	Code   int
	Output []byte
}

type CheckRun struct {
	Check  Check
	Exited Exited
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

type judging struct {
	judge  Judge
	reason string
}

func ParseRuns(runs []CheckRun, rules []Rule) Outcome {
	judges := map[string][]judging{}
	for _, run := range runs {
		judges[run.Check.Name] = []judging{{judge: Judge{Codes: map[int]Judgment{0: Passes{}, 1: TaskFailure{}}, Other: WorkflowFailure{}}, reason: "which is neither 0 nor 1"}}
	}
	ruled := map[string][]judging{}
	for _, rule := range rules {
		ruled[rule.Check] = append(ruled[rule.Check], judging{judge: rule.Judge, reason: fmt.Sprintf("which the judge of the rule %q maps to workflow-failure", rule.Name)})
	}
	maps.Copy(judges, ruled)
	outcome := Outcome(Passed{})
	for _, run := range runs {
		for _, j := range judges[run.Check.Name] {
			judgment, mapped := j.judge.Codes[run.Exited.Code]
			if !mapped {
				judgment = j.judge.Other
			}
			switch judgment.(type) {
			case Passes, Applies, NotApplies:
			case TaskFailure:
				outcome = outcome.Fail(fmt.Errorf("the check %q failed:\n%s", run.Check.Name, run.Exited.Output))
			case WorkflowFailure:
				outcome = outcome.Misbehave(fmt.Errorf("the check %q exited %d, %s, so it misbehaved:\n%s", run.Check.Name, run.Exited.Code, j.reason, run.Exited.Output))
			}
		}
	}
	return outcome
}
