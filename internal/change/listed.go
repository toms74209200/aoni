package change

import (
	"encoding/json"
	"fmt"
)

type FindingID int

//sumtype:decl
type Settleable interface {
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

func (l Listed) MarshalJSON() ([]byte, error) {
	switch f := l.Finding.(type) {
	case Task:
		return json.Marshal(struct {
			ID       FindingID `json:"id"`
			Severity string    `json:"severity"`
			Task
			Resolution string `json:"resolution,omitempty"`
		}{ID: l.ID, Severity: "task", Task: f, Resolution: l.Standing.String()})
	case Imo:
		return json.Marshal(struct {
			ID       FindingID `json:"id"`
			Severity string    `json:"severity"`
			Imo
			Resolution string `json:"resolution,omitempty"`
		}{ID: l.ID, Severity: "imo", Imo: f, Resolution: l.Standing.String()})
	case Nit:
		return json.Marshal(struct {
			ID       FindingID `json:"id"`
			Severity string    `json:"severity"`
			Nit
			Resolution string `json:"resolution,omitempty"`
		}{ID: l.ID, Severity: "nit", Nit: f, Resolution: l.Standing.String()})
	}
	return nil, fmt.Errorf("the finding %d has no severity to settle: %v", l.ID, l.Finding)
}
