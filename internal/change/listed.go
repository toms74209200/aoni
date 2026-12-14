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
	ID      FindingID
	Finding Settleable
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
		}{ID: l.ID, Severity: "task", Task: f})
	case Imo:
		return json.Marshal(struct {
			ID       FindingID `json:"id"`
			Severity string    `json:"severity"`
			Imo
		}{ID: l.ID, Severity: "imo", Imo: f})
	case Nit:
		return json.Marshal(struct {
			ID       FindingID `json:"id"`
			Severity string    `json:"severity"`
			Nit
		}{ID: l.ID, Severity: "nit", Nit: f})
	}
	return nil, fmt.Errorf("the finding %d has no severity to settle: %v", l.ID, l.Finding)
}
