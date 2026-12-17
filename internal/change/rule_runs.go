package change

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

//sumtype:decl
type RuleJudgment interface {
	ruleJudgment()
	MarshalText() ([]byte, error)
}

type RulePassed struct{}

type RuleViolated struct{}

type RuleWorkflowFailed struct{}

func (RulePassed) ruleJudgment()         {}
func (RuleViolated) ruleJudgment()       {}
func (RuleWorkflowFailed) ruleJudgment() {}

func (RulePassed) MarshalText() ([]byte, error)         { return []byte("passed"), nil }
func (RuleViolated) MarshalText() ([]byte, error)       { return []byte("violated"), nil }
func (RuleWorkflowFailed) MarshalText() ([]byte, error) { return []byte("workflow-failure"), nil }

type RuleRun map[string]RuleJudgment

type TransitionRun struct {
	Transition Transition `json:"transition"`
	Rules      RuleRun    `json:"rules"`
}

type RuleRunIndex int

//sumtype:decl
type RuleJudging interface {
	ruleJudging()
}

type Unruled struct{}

type Ruled struct {
	Run RuleRun
}

func (Unruled) ruleJudging() {}
func (Ruled) ruleJudging()   {}

//sumtype:decl
type Faults interface {
	faults()
}

type Faultless struct{}

type Faulted struct{}

func (Faultless) faults() {}
func (Faulted) faults()   {}

func ParseJudgedRules(judged []Judged) RuleJudging {
	run := RuleRun{}
	for _, judging := range judged {
		var rule string
		var judgment Judgment
		switch j := judging.(type) {
		case DefaultJudged:
			continue
		case ExitJudged:
			rule, judgment = j.Judge.Rule, j.Judge.exit().judgment(j.Exited.Code)
		case CommandJudged:
			rule, judgment = j.Judge.Rule, j.Judge.exit().judgment(j.Verdict.Code)
		case UnwrittenJudged:
			rule, judgment = j.Rule, WorkflowFailure{}
		}
		switch judgment.(type) {
		case Passes, Applies, NotApplies:
			run[rule] = RulePassed{}
		case TaskFailure, Charges:
			run[rule] = RuleViolated{}
		case WorkflowFailure:
			run[rule] = RuleWorkflowFailed{}
		}
	}
	if len(run) == 0 {
		return Unruled{}
	}
	return Ruled{Run: run}
}

func (r RuleRun) Faults() Faults {
	for _, judgment := range r {
		switch judgment.(type) {
		case RuleWorkflowFailed:
			return Faulted{}
		case RulePassed, RuleViolated:
		}
	}
	return Faultless{}
}

func ParseRuleRuns(count Count, record func(RuleRunIndex) LedgerRead) ([]TransitionRun, error) {
	recorded, err := entries("rule runs", count)
	if err != nil {
		return nil, err
	}
	runs := make([]TransitionRun, 0, recorded)
	for index := range RuleRunIndex(recorded) {
		var content []byte
		switch r := record(index).(type) {
		case Present:
			content = r.Content
		case Absent:
			return nil, fmt.Errorf("the ledger is broken: it counts %d rule runs but holds no rule run %d", recorded, index)
		case Unreadable:
			return nil, fmt.Errorf("cannot read the rule run %d in the ledger: %w", index, r.Err)
		default:
			return nil, fmt.Errorf("the rule run %d in the ledger was not read: %v", index, r)
		}
		var fields struct {
			Transition Transition        `json:"transition"`
			Rules      map[string]string `json:"rules"`
		}
		decoder := json.NewDecoder(bytes.NewReader(content))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&fields); err != nil || decoder.Decode(&json.RawMessage{}) != io.EOF || !slices.Contains([]Transition{OnTask, OnEdit}, fields.Transition) || len(fields.Rules) == 0 {
			return nil, fmt.Errorf("the ledger is broken: the rule run %d is not one JSON object of its transition, task or edit, and the judgment of each rule judged, passed, violated or workflow-failure: %s", index, content)
		}
		judgments := map[string]RuleJudgment{}
		for _, judgment := range []RuleJudgment{RulePassed{}, RuleViolated{}, RuleWorkflowFailed{}} {
			word, err := judgment.MarshalText()
			if err != nil {
				return nil, err
			}
			judgments[string(word)] = judgment
		}
		run := RuleRun{}
		for rule, word := range fields.Rules {
			judgment, known := judgments[word]
			if !known {
				return nil, fmt.Errorf("the ledger is broken: the rule run %d judges the rule %q %q, neither passed, violated nor workflow-failure: %s", index, rule, word, content)
			}
			run[rule] = judgment
		}
		runs = append(runs, TransitionRun{Transition: fields.Transition, Rules: run})
	}
	return runs, nil
}
