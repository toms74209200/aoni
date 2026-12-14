package change

import (
	"errors"
	"fmt"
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

func ParseRuns(runs []CheckRun, rules []Rule) Outcome {
	judging := map[string][]Rule{}
	for _, rule := range rules {
		judging[rule.Check] = append(judging[rule.Check], rule)
	}
	outcome := Outcome(Passed{})
	for _, run := range runs {
		for _, rule := range judging[run.Check.Name] {
			judgment, mapped := rule.Judge.Codes[run.Exited.Code]
			if !mapped {
				judgment = rule.Judge.Other
			}
			switch judgment.(type) {
			case Applies, NotApplies:
			case WorkflowFailure:
				outcome = outcome.Misbehave(fmt.Errorf("the check %q exited %d, which the judge of the rule %q maps to workflow-failure, so it misbehaved:\n%s", run.Check.Name, run.Exited.Code, rule.Name, run.Exited.Output))
			}
		}
		if len(judging[run.Check.Name]) > 0 {
			continue
		}
		switch run.Exited.Code {
		case 0:
		case 1:
			outcome = outcome.Fail(fmt.Errorf("the check %q failed:\n%s", run.Check.Name, run.Exited.Output))
		default:
			outcome = outcome.Misbehave(fmt.Errorf("the check %q exited %d, which is neither 0 nor 1, so it misbehaved:\n%s", run.Check.Name, run.Exited.Code, run.Exited.Output))
		}
	}
	return outcome
}
