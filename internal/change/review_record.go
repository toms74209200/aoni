package change

import (
	"encoding/json"
	"errors"
	"fmt"
)

//sumtype:decl
type Latest interface {
	Musts() []FindingID
	latest()
}

//sumtype:decl
type Saw interface {
	saw()
}

type FirstRound struct{}

type ReviewRecord struct {
	Review Review
	Saw    Saw
}

type Kept struct {
	Tree Tree `json:"tree"`
}

type Unkept struct{}

func (FirstRound) latest()   {}
func (ReviewRecord) latest() {}

func (Kept) saw()   {}
func (Unkept) saw() {}

func (FirstRound) Musts() []FindingID {
	return []FindingID{}
}

func (r ReviewRecord) Musts() []FindingID {
	musts := []FindingID{}
	for i, finding := range r.Review.Findings {
		switch finding.(type) {
		case Must:
			musts = append(musts, FindingID(i+1))
		case Task, Imo, Nit:
		}
	}
	return musts
}

func (r ReviewRecord) MarshalJSON() ([]byte, error) {
	review, reviewErr := json.Marshal(r.Review)
	saw, sawErr := json.Marshal(r.Saw)
	fields := map[string]json.RawMessage{}
	if err := errors.Join(reviewErr, sawErr, json.Unmarshal(review, &fields), json.Unmarshal(saw, &fields)); err != nil {
		return nil, fmt.Errorf("the review cannot be recorded: %w", err)
	}
	return json.Marshal(fields)
}
