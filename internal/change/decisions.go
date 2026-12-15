package change

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

type Decisions struct {
	Scope      string   `json:"scope"`
	DoneWhen   []string `json:"done_when"`
	Approach   string   `json:"approach"`
	CommitPlan []string `json:"commit_plan"`
	Skip       Skip     `json:"skip_human_review"`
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

func ParseDecisions(input []byte) (Decisions, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return Decisions{}, fmt.Errorf("the decisions are not one JSON object: %w", err)
	}
	if fields == nil {
		return Decisions{}, fmt.Errorf("the decisions are not one JSON object: %s", input)
	}
	var decisions Decisions
	targets := map[string]any{
		"scope":       &decisions.Scope,
		"done_when":   &decisions.DoneWhen,
		"approach":    &decisions.Approach,
		"commit_plan": &decisions.CommitPlan,
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if _, known := targets[key]; !known && key != skipKey {
			return Decisions{}, fmt.Errorf("the decisions hold the unknown key %q", key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(targets)) {
		value, given := fields[key]
		if !given {
			return Decisions{}, fmt.Errorf("the decisions lack %q", key)
		}
		if err := json.Unmarshal(value, targets[key]); err != nil {
			return Decisions{}, fmt.Errorf("the decision %q is of the wrong type: %w", key, err)
		}
	}
	for _, decision := range []struct {
		key   string
		items []string
	}{
		{key: "scope", items: []string{decisions.Scope}},
		{key: "done_when", items: decisions.DoneWhen},
		{key: "approach", items: []string{decisions.Approach}},
		{key: "commit_plan", items: decisions.CommitPlan},
	} {
		if len(decision.items) == 0 || slices.Contains(decision.items, "") {
			return Decisions{}, fmt.Errorf("the decision %q holds an empty or null value", decision.key)
		}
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
