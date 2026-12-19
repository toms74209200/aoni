package change

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

type Decisions struct {
	Scope      Word   `json:"scope"`
	DoneWhen   []Word `json:"done_when"`
	Approach   Word   `json:"approach"`
	CommitPlan []Word `json:"commit_plan"`
	Why        Reason `json:"why,omitzero"`
	WhyNot     Reason `json:"why_not,omitzero"`
	Skip       Skip   `json:"skip_human_review"`
}

//sumtype:decl
type Reason interface {
	IsZero() bool
	reason()
}

type Reasoned Word

type Unreasoned struct{}

func (Reasoned) reason()   {}
func (Unreasoned) reason() {}

func (Reasoned) IsZero() bool {
	return false
}

func (Unreasoned) IsZero() bool {
	return true
}

//sumtype:decl
type Skip interface {
	json.Marshaler
	skip()
}

type Skipped struct{}

type Unskipped struct{}

func (Skipped) skip()   {}
func (Unskipped) skip() {}

func (Skipped) MarshalJSON() ([]byte, error) {
	return []byte("true"), nil
}

func (Unskipped) MarshalJSON() ([]byte, error) {
	return []byte("false"), nil
}

const skipKey = "skip_human_review"

//sumtype:decl
type Unsaid interface {
	unsaid()
}

type ReasonsRequired struct{}

type ReasonsOptional struct{}

func (ReasonsRequired) unsaid() {}
func (ReasonsOptional) unsaid() {}

func ParseDecisions(input []byte, unsaid Unsaid) (Decisions, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return Decisions{}, fmt.Errorf("the decisions are not one JSON object: %w", err)
	}
	if fields == nil {
		return Decisions{}, fmt.Errorf("the decisions are not one JSON object: %s", input)
	}
	var decisions Decisions
	targets := map[string]field{
		"scope":       wordOf(&decisions.Scope),
		"done_when":   wordsOf(&decisions.DoneWhen),
		"approach":    wordOf(&decisions.Approach),
		"commit_plan": wordsOf(&decisions.CommitPlan),
	}
	reasons := map[string]*Reason{
		"why":     &decisions.Why,
		"why_not": &decisions.WhyNot,
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		_, target := targets[key]
		_, reason := reasons[key]
		if !target && !reason && key != skipKey {
			return Decisions{}, fmt.Errorf("the decisions hold the unknown key %q", key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(targets)) {
		value, given := fields[key]
		if !given {
			return Decisions{}, fmt.Errorf("the decisions lack %q", key)
		}
		if err := targets[key](fmt.Sprintf("the decision %q", key), value); err != nil {
			return Decisions{}, err
		}
	}
	for _, key := range slices.Sorted(maps.Keys(reasons)) {
		value, given := fields[key]
		if !given {
			switch unsaid.(type) {
			case ReasonsRequired:
				return Decisions{}, fmt.Errorf("the decisions lack %q", key)
			case ReasonsOptional:
				*reasons[key] = Unreasoned{}
			}
			continue
		}
		var said Word
		if err := wordOf(&said)(fmt.Sprintf("the decision %q", key), value); err != nil {
			return Decisions{}, err
		}
		*reasons[key] = Reasoned(said)
	}
	skip, err := parseSkip(fields[skipKey])
	if err != nil {
		return Decisions{}, err
	}
	decisions.Skip = skip
	return decisions, nil
}

func parseSkip(value json.RawMessage) (Skip, error) {
	if value == nil {
		return Unskipped{}, nil
	}
	var skip *bool
	if err := json.Unmarshal(value, &skip); err != nil || skip == nil {
		return nil, fmt.Errorf("the decision %q is neither true nor false: %s", skipKey, value)
	}
	if *skip {
		return Skipped{}, nil
	}
	return Unskipped{}, nil
}
