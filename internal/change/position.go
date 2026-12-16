package change

import (
	"encoding/json"
	"fmt"
)

type Position struct {
	File  string
	Side  Side
	Start int
	End   int
}

func (p Position) MarshalJSON() ([]byte, error) {
	position := func(side string) ([]byte, error) {
		return json.Marshal(struct {
			File  string `json:"file"`
			Side  string `json:"side"`
			Start int    `json:"start"`
			End   int    `json:"end"`
		}{File: p.File, Side: side, Start: p.Start, End: p.End})
	}
	switch p.Side.(type) {
	case OldSide:
		return position("old")
	case NewSide:
		return position("new")
	}
	return nil, fmt.Errorf("the lines %d to %d of %q are on no side: %v", p.Start, p.End, p.File, p.Side)
}

func parsePosition(path string, input json.RawMessage) (Position, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return Position{}, fmt.Errorf("%s is not one JSON object: %w", path, err)
	}
	if fields == nil {
		return Position{}, fmt.Errorf("%s is not one JSON object: %s", path, input)
	}
	return positionOf(path, fields)
}

func positionOf(path string, fields map[string]json.RawMessage) (Position, error) {
	var position Position
	if err := parseObject(path, path+".", "a position", fields, map[string]field{
		"file": text(&position.File),
		"side": func(path string, value json.RawMessage) error {
			var name string
			if err := json.Unmarshal(value, &name); err != nil {
				return fmt.Errorf("%s is of the wrong type: %w", path, err)
			}
			side, known := map[string]Side{"old": OldSide{}, "new": NewSide{}}[name]
			if !known {
				return fmt.Errorf("%s %q is neither \"old\" nor \"new\"", path, name)
			}
			position.Side = side
			return nil
		},
		"start": number(func(line int) {
			position.Start = line
		}),
		"end": number(func(line int) {
			position.End = line
		}),
	}); err != nil {
		return Position{}, err
	}
	if position.End < position.Start {
		return Position{}, fmt.Errorf("%s.end %d is before %s.start %d", path, position.End, path, position.Start)
	}
	return position, nil
}
