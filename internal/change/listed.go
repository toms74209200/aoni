package change

import (
	"encoding/json"
	"errors"
	"fmt"
)

type FindingID int

//sumtype:decl
type ListedFinding interface {
	Severity() string
	listedFinding()
}

type Listed struct {
	ID       FindingID
	Finding  ListedFinding
	Standing Standing
}

type ListedMust struct {
	Must    Must
	Dispute Disputing
}

func (ListedMust) listedFinding() {}
func (Task) listedFinding()       {}
func (Imo) listedFinding()        {}
func (Nit) listedFinding()        {}

func (ListedMust) Severity() string {
	return "must"
}

func (Task) Severity() string {
	return "task"
}

func (Imo) Severity() string {
	return "imo"
}

func (Nit) Severity() string {
	return "nit"
}

func (l Listed) MarshalJSON() ([]byte, error) {
	shown, reason, kept := any(l.Finding), Word(""), false
	switch f := l.Finding.(type) {
	case ListedMust:
		shown = f.Must
		switch d := f.Dispute.(type) {
		case Dispute:
			reason = d.Reason
		case KeptAfterDispute:
			kept = true
		case Undisputed:
		}
	case Task, Imo, Nit:
	}
	finding, findingErr := json.Marshal(shown)
	listing, listingErr := json.Marshal(struct {
		ID         FindingID `json:"id"`
		Severity   string    `json:"severity"`
		Resolution string    `json:"resolution,omitempty"`
		Dispute    Word      `json:"dispute,omitempty"`
		Kept       bool      `json:"kept,omitempty"`
	}{ID: l.ID, Severity: l.Finding.Severity(), Resolution: l.Standing.String(), Dispute: reason, Kept: kept})
	fields := map[string]json.RawMessage{}
	if err := errors.Join(findingErr, listingErr, json.Unmarshal(finding, &fields), json.Unmarshal(listing, &fields)); err != nil {
		return nil, fmt.Errorf("the finding %d cannot be listed: %w", l.ID, err)
	}
	return json.Marshal(fields)
}
