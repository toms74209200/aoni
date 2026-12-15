package change

import (
	"encoding/json"
	"errors"
	"fmt"
)

//sumtype:decl
type Saw interface {
	saw()
}

type ReviewRecord struct {
	Review Review
	Saw    Saw
}

type Kept struct {
	Tree Tree `json:"tree"`
}

type Unkept struct{}

func (Kept) saw()   {}
func (Unkept) saw() {}

func (r ReviewRecord) MarshalJSON() ([]byte, error) {
	review, reviewErr := json.Marshal(r.Review)
	saw, sawErr := json.Marshal(r.Saw)
	fields := map[string]json.RawMessage{}
	if err := errors.Join(reviewErr, sawErr, json.Unmarshal(review, &fields), json.Unmarshal(saw, &fields)); err != nil {
		return nil, fmt.Errorf("the review cannot be recorded: %w", err)
	}
	return json.Marshal(fields)
}
