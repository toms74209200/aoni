package change

import (
	"encoding/json"
	"fmt"
)

//sumtype:decl
type FindingOutline interface {
	findingOutline()
}

type MustOutline struct {
	ID      FindingID
	Policy  PolicyID
	Repeats Repetition
}

type LesserOutline struct {
	ID       FindingID      `json:"id"`
	Severity LesserSeverity `json:"severity"`
}

type LesserSeverity string

const (
	LesserTask LesserSeverity = "task"
	LesserImo  LesserSeverity = "imo"
	LesserNit  LesserSeverity = "nit"
)

func (MustOutline) findingOutline()   {}
func (LesserOutline) findingOutline() {}

func (m MustOutline) MarshalJSON() ([]byte, error) {
	kept := false
	switch m.Repeats.(type) {
	case RepeatsDisputed:
		kept = true
	case RepeatsUndisputed, RepeatsNothing:
	}
	return json.Marshal(struct {
		ID       FindingID  `json:"id"`
		Severity string     `json:"severity"`
		Policy   PolicyID   `json:"policy"`
		Repeats  Repetition `json:"repeats,omitzero"`
		Kept     bool       `json:"kept,omitempty"`
	}{ID: m.ID, Severity: "must", Policy: m.Policy, Repeats: m.Repeats, Kept: kept})
}

func ParseFindingOutline(content []byte) (FindingOutline, error) {
	var fields struct {
		ID       int     `json:"id"`
		Severity string  `json:"severity"`
		Policy   *string `json:"policy"`
		Repeats  *int    `json:"repeats"`
		Kept     bool    `json:"kept"`
	}
	if err := json.Unmarshal(content, &fields); err != nil {
		return nil, fmt.Errorf("the finding %s is of the wrong shape: %w", content, err)
	}
	id, err := parseFindingID(fields.ID)
	if err != nil {
		return nil, fmt.Errorf("the finding %s has no id: %w", content, err)
	}
	var repeats Repetition = RepeatsNothing{}
	if fields.Repeats != nil {
		repeated, err := parseFindingID(*fields.Repeats)
		if err != nil {
			return nil, fmt.Errorf("the finding %s repeats none: %w", content, err)
		}
		repeats = RepeatsUndisputed(repeated)
		if fields.Kept {
			repeats = RepeatsDisputed(repeated)
		}
	}
	switch fields.Severity {
	case "must":
		if fields.Policy != nil && (fields.Repeats != nil || !fields.Kept) {
			policy, err := parsePolicyID(*fields.Policy)
			if err != nil {
				return nil, fmt.Errorf("the finding %s is of no policy: %w", content, err)
			}
			return MustOutline{ID: id, Policy: policy, Repeats: repeats}, nil
		}
	case string(LesserTask), string(LesserImo), string(LesserNit):
		if fields.Policy == nil && fields.Repeats == nil && !fields.Kept {
			return LesserOutline{ID: id, Severity: LesserSeverity(fields.Severity)}, nil
		}
	}
	return nil, fmt.Errorf("the finding %s is neither a must finding of a policy nor a task, an imo or a nit finding of none", content)
}
