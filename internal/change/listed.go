package change

import (
	"encoding/json"
	"errors"
	"fmt"
)

type FindingID int

//sumtype:decl
type Settleable interface {
	Severity() string
	settleable()
}

type Listed struct {
	ID       FindingID
	Finding  Settleable
	Standing Standing
}

func (Task) settleable() {}
func (Imo) settleable()  {}
func (Nit) settleable()  {}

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
	finding, findingErr := json.Marshal(l.Finding)
	listing, listingErr := json.Marshal(struct {
		ID         FindingID `json:"id"`
		Severity   string    `json:"severity"`
		Resolution string    `json:"resolution,omitempty"`
	}{ID: l.ID, Severity: l.Finding.Severity(), Resolution: l.Standing.String()})
	fields := map[string]json.RawMessage{}
	if err := errors.Join(findingErr, listingErr, json.Unmarshal(finding, &fields), json.Unmarshal(listing, &fields)); err != nil {
		return nil, fmt.Errorf("the finding %d cannot be listed: %w", l.ID, err)
	}
	return json.Marshal(fields)
}
