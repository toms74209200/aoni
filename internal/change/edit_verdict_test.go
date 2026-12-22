//go:build small

package change

import (
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseEditVerdictProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseEditVerdict with a passed outcome then returns 0 entering the tree as passed", property: func(id [20]byte) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			got, err := ParseEditVerdict(Edited{Tree: tree}, Passed{}, UnderCeilings{})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 0, Cause: nil, Entry: EditPass{Tree: tree}})
		}},
		{name: "when ParseEditVerdict with a failed outcome then returns 1 with its error entering the tree as failed with its report", property: func(id [20]byte, report string) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			got, err := ParseEditVerdict(Edited{Tree: tree}, Failed{Err: cause}, UnderCeilings{})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 1, Cause: cause, Entry: EditFailure{Tree: tree, Report: report}})
		}},
		{name: "when ParseEditVerdict with a misbehaved outcome then returns 2 with its error entering the tree as misbehaving with its report", property: func(id [20]byte, report string) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			got, err := ParseEditVerdict(Edited{Tree: tree}, Misbehaved{Err: cause}, UnderCeilings{})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 2, Cause: cause, Entry: EditMisbehavior{Tree: tree, Report: report}})
		}},
		{name: "when ParseEditVerdict with a passed outcome over the limit of exceptions then returns 1 entering the tree as failed with the exceptions", property: func(id [20]byte, rule string, file string, exceptions uint8) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			exceeded := Exceeded{Rule: rule, File: file, Exceptions: int(exceptions) + 1, Limit: int(exceptions)}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Passed{}, OverCeilings{Checks: []TimeReport{}, Rules: []Reached{exceeded}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 1, Cause: nil, Entry: EditFailure{Tree: tree, Report: exceeded.String()}})
		}},
		{name: "when ParseEditVerdict with a failed outcome over the limit of exceptions then returns 1 with its error entering the tree as failed with its report and the exceptions", property: func(id [20]byte, report string, rule string, file string, exceptions uint8) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			exceeded := Exceeded{Rule: rule, File: file, Exceptions: int(exceptions) + 1, Limit: int(exceptions)}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Failed{Err: cause}, OverCeilings{Checks: []TimeReport{}, Rules: []Reached{exceeded}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 1, Cause: cause, Entry: EditFailure{Tree: tree, Report: report + "\n" + exceeded.String()}})
		}},
		{name: "when ParseEditVerdict with a misbehaved outcome over the limit of exceptions then returns 2 with its error entering the tree as misbehaving with its report and the exceptions", property: func(id [20]byte, report string, rule string, file string, exceptions uint8) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			exceeded := Exceeded{Rule: rule, File: file, Exceptions: int(exceptions) + 1, Limit: int(exceptions)}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Misbehaved{Err: cause}, OverCeilings{Checks: []TimeReport{}, Rules: []Reached{exceeded}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 2, Cause: cause, Entry: EditMisbehavior{Tree: tree, Report: report + "\n" + exceeded.String()}})
		}},
		{name: "when ParseEditVerdict with a passed outcome reaching the stop of a rule then returns 1 entering the tree as failed with the stop", property: func(id [20]byte, rule string, violations uint8) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			reached := RuleTally{Rule: rule, Of: OfViolations{}, Bound: AtStop{}, Hits: int(violations), Counted: int(violations), Count: RuleCount{Violations: int(violations), Runs: int(violations)}}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Passed{}, OverCeilings{Checks: []TimeReport{}, Rules: []Reached{reached}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 1, Cause: nil, Entry: EditFailure{Tree: tree, Report: reached.String()}})
		}},
		{name: "when ParseEditVerdict with a failed outcome reaching the stop of a rule then returns 1 with its error entering the tree as failed with its report and the stop", property: func(id [20]byte, report string, rule string, violations uint8) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			reached := RuleTally{Rule: rule, Of: OfViolations{}, Bound: AtStop{}, Hits: int(violations), Counted: int(violations), Count: RuleCount{Violations: int(violations), Runs: int(violations)}}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Failed{Err: cause}, OverCeilings{Checks: []TimeReport{}, Rules: []Reached{reached}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 1, Cause: cause, Entry: EditFailure{Tree: tree, Report: report + "\n" + reached.String()}})
		}},
		{name: "when ParseEditVerdict with a misbehaved outcome reaching the stop of [workflow-failure] then returns 2 with its error entering the tree as misbehaving with its report and the stop", property: func(id [20]byte, report string, rule string, failures uint8) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			reached := RuleTally{Rule: rule, Of: OfWorkflowFailures{}, Bound: AtStop{}, Hits: int(failures), Counted: int(failures), Count: RuleCount{Violations: int(failures), Runs: int(failures)}}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Misbehaved{Err: cause}, OverCeilings{Checks: []TimeReport{}, Rules: []Reached{reached}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 2, Cause: cause, Entry: EditMisbehavior{Tree: tree, Report: report + "\n" + reached.String()}})
		}},
		{name: "when ParseEditVerdict with a passed outcome reaching several stops then returns 1 entering the tree as failed with each stop in order", property: func(id [20]byte, rule string, file string, exceptions uint8) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			reached := RuleTally{Rule: rule, Of: OfViolations{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}
			exceeded := Exceeded{Rule: rule, File: file, Exceptions: int(exceptions) + 1, Limit: int(exceptions)}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Passed{}, OverCeilings{Checks: []TimeReport{}, Rules: []Reached{reached, exceeded}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 1, Cause: nil, Entry: EditFailure{Tree: tree, Report: reached.String() + "\n" + exceeded.String()}})
		}},
		{name: "when ParseEditVerdict with a passed outcome reaching the stop of a time budget then returns 1 entering the tree as failed with the stop", property: func(id [20]byte, check string, overruns uint8) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			spent := TimeReport{Check: check, Overruns: int(overruns), Counted: int(overruns), Limit: TimeCount{Violations: int(overruns), Runs: int(overruns)}}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Passed{}, OverCeilings{Checks: []TimeReport{spent}, Rules: []Reached{}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 1, Cause: nil, Entry: EditFailure{Tree: tree, Report: fmt.Sprintf("the check %q ran over the time of its size in %d of its latest %d runs, which reaches the stop of its time budget, { violations = %d, runs = %d }", check, overruns, overruns, overruns, overruns)}})
		}},
		{name: "when ParseEditVerdict with a misbehaved outcome reaching the stop of a time budget and of a rule then returns 2 with its error entering the tree as misbehaving with its report, the check and the rule in order", property: func(id [20]byte, report string, check string, rule string) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			spent := TimeReport{Check: check, Overruns: 1, Counted: 1, Limit: TimeCount{Violations: 1, Runs: 1}}
			reached := RuleTally{Rule: rule, Of: OfViolations{}, Bound: AtStop{}, Hits: 1, Counted: 1, Count: RuleCount{Violations: 1, Runs: 1}}
			got, err := ParseEditVerdict(Edited{Tree: tree}, Misbehaved{Err: cause}, OverCeilings{Checks: []TimeReport{spent}, Rules: []Reached{reached}})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 2, Cause: cause, Entry: EditMisbehavior{Tree: tree, Report: report + "\n" + fmt.Sprintf("the check %q ran over the time of its size in 1 of its latest 1 runs, which reaches the stop of its time budget, { violations = 1, runs = 1 }", check) + "\n" + reached.String()}})
		}},
		{name: "when ParseEditVerdict with a ceiling of no known case then returns an error", property: func(id [20]byte) bool {
			_, err := ParseEditVerdict(Edited{Tree: Tree(hex.EncodeToString(id[:]))}, Passed{}, nil)
			return fmt.Sprint(err) == "the limits of the edit checks came to no ceiling: <nil>"
		}},
		{name: "when ParseEditVerdict with an outcome of no known case then returns an error", property: func(id [20]byte) bool {
			_, err := ParseEditVerdict(Edited{Tree: Tree(hex.EncodeToString(id[:]))}, nil, UnderCeilings{})
			return fmt.Sprint(err) == "the edit checks came to no outcome: <nil>"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
