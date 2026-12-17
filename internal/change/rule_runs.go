package change

import (
	"encoding/json"
	"fmt"
)

type RuleRun struct {
	Violations       map[string]bool `json:"violations"`
	WorkflowFailures map[string]bool `json:"workflow-failures"`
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
	run := RuleRun{Violations: map[string]bool{}, WorkflowFailures: map[string]bool{}}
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
			run.Violations[rule], run.WorkflowFailures[rule] = false, false
		case TaskFailure, Charges:
			run.Violations[rule], run.WorkflowFailures[rule] = true, false
		case WorkflowFailure:
			run.Violations[rule], run.WorkflowFailures[rule] = false, true
		}
	}
	if len(run.Violations) == 0 {
		return Unruled{}
	}
	return Ruled{Run: run}
}

func (r RuleRun) Faults() Faults {
	for _, failed := range r.WorkflowFailures {
		if failed {
			return Faulted{}
		}
	}
	return Faultless{}
}

func ParseRuleRuns(count Count, record func(RuleRunIndex) LedgerRead) ([]RuleRun, error) {
	recorded, err := entries("rule runs", count)
	if err != nil {
		return nil, err
	}
	runs := make([]RuleRun, 0, recorded)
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
		var run RuleRun
		if err := json.Unmarshal(content, &run); err != nil || run.Violations == nil || run.WorkflowFailures == nil {
			return nil, fmt.Errorf("the ledger is broken: the rule run %d is not one JSON object of the rules violated and of the rules whose workflow failed: %s", index, content)
		}
		runs = append(runs, run)
	}
	return runs, nil
}
