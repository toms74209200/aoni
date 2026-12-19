package change

import (
	"encoding"
	"encoding/json"
	"fmt"
)

//sumtype:decl
type Place interface {
	place()
}

//sumtype:decl
type Side interface {
	encoding.TextMarshaler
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
	Sha  Sha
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

func (NewSide) MarshalText() ([]byte, error) {
	return []byte("new"), nil
}

func (OldSide) MarshalText() ([]byte, error) {
	return []byte("old"), nil
}

func parseSide(name string) (Side, bool) {
	side, known := map[string]Side{"old": OldSide{}, "new": NewSide{}}[name]
	return side, known
}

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
			Side Side   `json:"side"`
		}{File: f.File, Line: f.Line, Side: f.Side})
	}
	return nil, fmt.Errorf("the line %d of %q is on no side: %v", f.Line, f.File, f.Side)
}

func (c Commit) MarshalJSON() ([]byte, error) {
	switch p := c.Part.(type) {
	case WholeCommit:
		return json.Marshal(struct {
			Commit Sha `json:"commit"`
		}{Commit: c.Sha})
	case BodyLine:
		return json.Marshal(struct {
			Commit   Sha `json:"commit"`
			BodyLine int `json:"body-line"`
		}{Commit: c.Sha, BodyLine: p.Line})
	}
	return nil, fmt.Errorf("the commit %q has no part: %v", c.Sha, c.Part)
}
