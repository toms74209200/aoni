package change

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

//sumtype:decl
type Reading interface {
	IsZero() bool
	severity()
}

//sumtype:decl
type ShiftRight interface {
	IsZero() bool
	shiftRight()
}

type Unread struct{}

type ReadAsMust struct{}

type ReadAsImo struct{}

type ReadAsNit struct{}

type ReadAsTask struct{}

type Unmarked struct{}

type ShiftedRight struct{}

type NotShiftedRight struct{}

type Classification struct {
	Severity   Reading    `json:"severity,omitzero"`
	ShiftRight ShiftRight `json:"shift-right,omitzero"`
}

type Talk []Entry

func (Unread) severity()     {}
func (ReadAsMust) severity() {}
func (ReadAsImo) severity()  {}
func (ReadAsNit) severity()  {}
func (ReadAsTask) severity() {}

func (Unmarked) shiftRight()        {}
func (ShiftedRight) shiftRight()    {}
func (NotShiftedRight) shiftRight() {}

func (Unread) IsZero() bool {
	return true
}

func (ReadAsMust) IsZero() bool {
	return false
}

func (ReadAsImo) IsZero() bool {
	return false
}

func (ReadAsNit) IsZero() bool {
	return false
}

func (ReadAsTask) IsZero() bool {
	return false
}

func (Unmarked) IsZero() bool {
	return true
}

func (ShiftedRight) IsZero() bool {
	return false
}

func (NotShiftedRight) IsZero() bool {
	return false
}

func (ReadAsMust) MarshalText() ([]byte, error) {
	return []byte("must"), nil
}

func (ReadAsImo) MarshalText() ([]byte, error) {
	return []byte("imo"), nil
}

func (ReadAsNit) MarshalText() ([]byte, error) {
	return []byte("nit"), nil
}

func (ReadAsTask) MarshalText() ([]byte, error) {
	return []byte("task"), nil
}

func (ShiftedRight) MarshalJSON() ([]byte, error) {
	return []byte("true"), nil
}

func (NotShiftedRight) MarshalJSON() ([]byte, error) {
	return []byte("false"), nil
}

func (c *Classification) Take(given Classification) {
	switch s := given.Severity.(type) {
	case ReadAsMust, ReadAsImo, ReadAsNit, ReadAsTask:
		c.Severity = s
	case Unread:
	}
	switch m := given.ShiftRight.(type) {
	case ShiftedRight, NotShiftedRight:
		c.ShiftRight = m
	case Unmarked:
	}
}

func (t Talk) Classification() Classification {
	classified := unclassified
	for _, entry := range t {
		switch e := entry.(type) {
		case Answer:
		case ThreadAnswer:
			classified.Take(e.Classification)
		case Reply:
			classified.Take(e.Classification)
		}
	}
	return classified
}

var unclassified = Classification{Severity: Unread{}, ShiftRight: Unmarked{}}

var classifications = map[string]func(*Classification) field{
	"severity": func(target *Classification) field {
		return func(path string, value json.RawMessage) error {
			var name string
			if err := json.Unmarshal(value, &name); err != nil {
				return fmt.Errorf("%s is of the wrong type: %w", path, err)
			}
			severity, known := map[string]Reading{"must": ReadAsMust{}, "imo": ReadAsImo{}, "nit": ReadAsNit{}, "task": ReadAsTask{}}[name]
			if !known {
				return fmt.Errorf("%s %q is none of \"must\", \"imo\", \"nit\" and \"task\"", path, name)
			}
			target.Severity = severity
			return nil
		}
	},
	"shift-right": func(target *Classification) field {
		return func(path string, value json.RawMessage) error {
			mark, known := map[string]ShiftRight{"true": ShiftedRight{}, "false": NotShiftedRight{}}[string(value)]
			if !known {
				return fmt.Errorf("%s %s is neither true nor false", path, value)
			}
			target.ShiftRight = mark
			return nil
		}
	},
}

var classificationKeys = slices.Sorted(maps.Keys(classifications))

func classifying(target *Classification) map[string]field {
	*target = unclassified
	parsers := make(map[string]field, len(classifications))
	for key, parse := range classifications {
		parsers[key] = parse(target)
	}
	return parsers
}
