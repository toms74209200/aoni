package change

import (
	"encoding/json"
	"fmt"
)

//sumtype:decl
type Place interface {
	place()
}

//sumtype:decl
type Side interface {
	side()
}

//sumtype:decl
type CommitPart interface {
	commitPart()
}

type FileLine struct {
	File string
	Line int
	Side Side
}

type Commit struct {
	Sha  string
	Part CommitPart
}

type NewSide struct{}

type OldSide struct{}

type WholeCommit struct{}

type BodyLine struct {
	Line int
}

func (FileLine) place() {}
func (Commit) place()   {}

func (NewSide) side() {}
func (OldSide) side() {}

func (WholeCommit) commitPart() {}
func (BodyLine) commitPart()    {}

func (f FileLine) MarshalJSON() ([]byte, error) {
	switch f.Side.(type) {
	case NewSide:
		return json.Marshal(struct {
			File string `json:"file"`
			Line int    `json:"line"`
		}{File: f.File, Line: f.Line})
	case OldSide:
		return json.Marshal(struct {
			File string `json:"file"`
			Line int    `json:"line"`
			Side string `json:"side"`
		}{File: f.File, Line: f.Line, Side: "old"})
	}
	return nil, fmt.Errorf("the line %d of %q is on no side: %v", f.Line, f.File, f.Side)
}

func (c Commit) MarshalJSON() ([]byte, error) {
	switch p := c.Part.(type) {
	case WholeCommit:
		return json.Marshal(struct {
			Commit string `json:"commit"`
		}{Commit: c.Sha})
	case BodyLine:
		return json.Marshal(struct {
			Commit   string `json:"commit"`
			BodyLine int    `json:"body-line"`
		}{Commit: c.Sha, BodyLine: p.Line})
	}
	return nil, fmt.Errorf("the commit %q has no part: %v", c.Sha, c.Part)
}
