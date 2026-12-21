package change

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

type WaitScale float64

func ParseWaitScale(value string, set bool) (WaitScale, error) {
	if !set {
		return 1, nil
	}
	scale, err := strconv.ParseFloat(value, 64)
	if err != nil || !(scale > 0) || math.IsInf(scale, 1) {
		return 0, fmt.Errorf("AONI_WAIT_SCALE is %q, not a positive number", value)
	}
	return WaitScale(scale), nil
}

//sumtype:decl
type WaitLimit interface {
	waitLimit()
	Clip(start time.Time, now time.Time, sleep Sleep) WaitStep
}

type Unlimited struct{}

type TimeLimit struct {
	After time.Duration
}

func (Unlimited) waitLimit() {}
func (TimeLimit) waitLimit() {}

func (Unlimited) Clip(_ time.Time, _ time.Time, sleep Sleep) WaitStep {
	return sleep
}

func (t TimeLimit) Clip(start time.Time, now time.Time, sleep Sleep) WaitStep {
	left := start.Add(t.After).Sub(now)
	if left <= 0 {
		return Stop{}
	}
	sleep.For = min(sleep.For, left)
	return sleep
}

type Schedule struct {
	Scale WaitScale
	Limit WaitLimit
	Start time.Time
}

//sumtype:decl
type NextCheck interface {
	nextCheck()
	Step(schedule Schedule, round int, jitter float64, now time.Time) WaitStep
}

type CheckAnswered struct{}

type CheckAwaiting struct {
	For Awaited
}

func (CheckAnswered) nextCheck() {}
func (CheckAwaiting) nextCheck() {}

func (CheckAnswered) Step(Schedule, int, float64, time.Time) WaitStep {
	return Stop{}
}

func (c CheckAwaiting) Step(schedule Schedule, round int, jitter float64, now time.Time) WaitStep {
	nominal := min(30*time.Second<<min(round-1, 5), 10*time.Minute)
	sleep := Sleep{For: time.Duration(float64(nominal) * float64(schedule.Scale) * (1 + jitter) / 2), Awaited: c.For}
	return schedule.Limit.Clip(schedule.Start, now, sleep)
}

func Awaits(state State) NextCheck {
	if pr, in := state.(PR); in {
		switch a := pr.Action.(type) {
		case Wait:
			return CheckAwaiting(a)
		case AwaitingReviewers:
			return CheckAwaiting{For: a}
		case OpenPR, FixPR, Continue, MergedPR, ToReview, HandToHuman, ReviewWorkflow, GuideHuman:
		}
	}
	return CheckAnswered{}
}

//sumtype:decl
type WaitStep interface {
	waitStep()
}

type Sleep struct {
	For     time.Duration
	Awaited Awaited
}

type Stop struct{}

func (Sleep) waitStep() {}
func (Stop) waitStep()  {}

func (s Sleep) String() string {
	return "waiting for " + s.Awaited.Naming() + "; checking again in " + s.For.String()
}
