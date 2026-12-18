package change

import (
	"encoding"
	"encoding/json"
	"fmt"
)

type ResolutionIndex int

//sumtype:decl
type Standing interface {
	fmt.Stringer
	standing()
}

//sumtype:decl
type Settlement interface {
	Standing
	encoding.TextMarshaler
	settlement()
}

type Unresolved struct{}

type Accepted struct{}

type Declined struct{}

type Resolution struct {
	ID         FindingID  `json:"id"`
	Settlement Settlement `json:"resolution"`
}

func (Unresolved) standing() {}
func (Accepted) standing()   {}
func (Declined) standing()   {}

func (Accepted) settlement() {}
func (Declined) settlement() {}

func (Unresolved) String() string {
	return ""
}

func (Accepted) String() string {
	return "accepted"
}

func (Declined) String() string {
	return "declined"
}

func (a Accepted) MarshalText() ([]byte, error) {
	return []byte(a.String()), nil
}

func (d Declined) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

func ParseResolution(input []byte) (Resolution, error) {
	var fields struct {
		ID         int    `json:"id"`
		Resolution string `json:"resolution"`
	}
	if err := json.Unmarshal(input, &fields); err != nil {
		return Resolution{}, fmt.Errorf("the resolution is not one JSON object of an id and a resolution: %w", err)
	}
	return resolution(fields.ID, fields.Resolution)
}

func resolution(id int, name string) (Resolution, error) {
	found, err := parseFindingID(id)
	if err != nil {
		return Resolution{}, err
	}
	settled, err := parseSettlement(name)
	if err != nil {
		return Resolution{}, err
	}
	return Resolution{ID: found, Settlement: settled}, nil
}

func parseFindingID(id int) (FindingID, error) {
	if id < 1 {
		return 0, fmt.Errorf("the id %d names no finding: ids count the findings of the review from 1", id)
	}
	return FindingID(id), nil
}

func parseSettlement(name string) (Settlement, error) {
	settled, known := map[string]Settlement{Accepted{}.String(): Accepted{}, Declined{}.String(): Declined{}}[name]
	if !known {
		return nil, fmt.Errorf("the resolution %q is neither accepted nor declined", name)
	}
	return settled, nil
}
