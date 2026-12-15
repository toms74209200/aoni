package change

import (
	"encoding/json"
	"fmt"
	"slices"
)

type Reading string

const (
	Unread     Reading = ""
	ReadAsMust Reading = "must"
	ReadAsImo  Reading = "imo"
	ReadAsNit  Reading = "nit"
	ReadAsTask Reading = "task"
)

type ShiftRight string

const (
	Unmarked        ShiftRight = ""
	ShiftedRight    ShiftRight = "true"
	NotShiftedRight ShiftRight = "false"
)

type Classification struct {
	Severity   Reading    `json:"severity,omitzero"`
	ShiftRight ShiftRight `json:"shift-right,omitzero"`
}

type Talk []Entry

var classifications = map[string]func(*Classification) field{
	"severity": func(target *Classification) field {
		return func(path string, value json.RawMessage) error {
			var name string
			if err := json.Unmarshal(value, &name); err != nil {
				return fmt.Errorf("%s is of the wrong type: %w", path, err)
			}
			if !slices.Contains([]Reading{ReadAsMust, ReadAsImo, ReadAsNit, ReadAsTask}, Reading(name)) {
				return fmt.Errorf("%s %q is none of \"must\", \"imo\", \"nit\" and \"task\"", path, name)
			}
			target.Severity = Reading(name)
			return nil
		}
	},
	"shift-right": func(target *Classification) field {
		return func(path string, value json.RawMessage) error {
			if !slices.Contains([]ShiftRight{ShiftedRight, NotShiftedRight}, ShiftRight(value)) {
				return fmt.Errorf("%s %s is neither true nor false", path, value)
			}
			target.ShiftRight = ShiftRight(value)
			return nil
		}
	},
}

func (m ShiftRight) MarshalJSON() ([]byte, error) {
	return []byte(m), nil
}

func (c *Classification) Take(given Classification) {
	switch given.Severity {
	case ReadAsMust, ReadAsImo, ReadAsNit, ReadAsTask:
		c.Severity = given.Severity
	case Unread:
	}
	switch given.ShiftRight {
	case ShiftedRight, NotShiftedRight:
		c.ShiftRight = given.ShiftRight
	case Unmarked:
	}
}

func (t Talk) Classification() Classification {
	var classified Classification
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

func classifying(target *Classification) map[string]field {
	parsers := make(map[string]field, len(classifications))
	for key, parse := range classifications {
		parsers[key] = parse(target)
	}
	return parsers
}
