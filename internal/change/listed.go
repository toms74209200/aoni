package change

import (
	"encoding/json"
	"errors"
	"fmt"
)

type FindingID int

type Listed struct {
	ID       FindingID
	Finding  Finding
	Standing Standing
	Dispute  Disputing
}

func (Must) Severity() string {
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
	var reason Word
	switch d := l.Dispute.(type) {
	case Dispute:
		reason = d.Reason
	case Undisputed:
	}
	finding, findingErr := json.Marshal(l.Finding)
	listing, listingErr := json.Marshal(struct {
		ID         FindingID `json:"id"`
		Severity   string    `json:"severity"`
		Resolution string    `json:"resolution,omitempty"`
		Dispute    Word      `json:"dispute,omitempty"`
	}{ID: l.ID, Severity: l.Finding.Severity(), Resolution: l.Standing.String(), Dispute: reason})
	fields := map[string]json.RawMessage{}
	if err := errors.Join(findingErr, listingErr, json.Unmarshal(finding, &fields), json.Unmarshal(listing, &fields)); err != nil {
		return nil, fmt.Errorf("the finding %d cannot be listed: %w", l.ID, err)
	}
	return json.Marshal(fields)
}
