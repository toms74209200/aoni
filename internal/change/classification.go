package change

import (
	"encoding/json"
	"errors"
	"fmt"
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

//sumtype:decl
type Breaking interface {
	IsZero() bool
	breaking()
}

type Unread struct{}

type ReadAsMust struct {
	Policy Breaking
}

type NoPolicy struct{}

type NamedPolicy struct {
	Name Word
}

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

func (NoPolicy) breaking()    {}
func (NamedPolicy) breaking() {}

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

func (NoPolicy) IsZero() bool {
	return true
}

func (NamedPolicy) IsZero() bool {
	return false
}

func (p NamedPolicy) MarshalText() ([]byte, error) {
	return []byte(p.Name), nil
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

func (c Classification) policy() Breaking {
	switch s := c.Severity.(type) {
	case ReadAsMust:
		return s.Policy
	case Unread, ReadAsImo, ReadAsNit, ReadAsTask:
	}
	return NoPolicy{}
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

var classificationKeys = []string{"policy", "severity", "shift-right"}

func classified(target *Classification, parse func(parsers map[string]field) error) error {
	*target = unclassified
	named := Breaking(NoPolicy{})
	if err := parse(map[string]field{
		"severity": func(path string, value json.RawMessage) error {
			var name string
			if err := json.Unmarshal(value, &name); err != nil {
				return fmt.Errorf("%s is of the wrong type: %w", path, err)
			}
			severity, known := map[string]Reading{"must": ReadAsMust{Policy: NoPolicy{}}, "imo": ReadAsImo{}, "nit": ReadAsNit{}, "task": ReadAsTask{}}[name]
			if !known {
				return fmt.Errorf("%s %q is none of \"must\", \"imo\", \"nit\" and \"task\"", path, name)
			}
			target.Severity = severity
			return nil
		},
		"shift-right": func(path string, value json.RawMessage) error {
			mark, known := map[string]ShiftRight{"true": ShiftedRight{}, "false": NotShiftedRight{}}[string(value)]
			if !known {
				return fmt.Errorf("%s %s is neither true nor false", path, value)
			}
			target.ShiftRight = mark
			return nil
		},
		"policy": policyOf(&named),
	}); err != nil {
		return err
	}
	switch named.(type) {
	case NoPolicy:
		return nil
	case NamedPolicy:
	}
	const besideAnother = "policy is given beside the severity %q, but a policy is named beside the severity \"must\" only"
	switch target.Severity.(type) {
	case ReadAsMust:
		target.Severity = ReadAsMust{Policy: named}
		return nil
	case ReadAsImo:
		return fmt.Errorf(besideAnother, "imo")
	case ReadAsNit:
		return fmt.Errorf(besideAnother, "nit")
	case ReadAsTask:
		return fmt.Errorf(besideAnother, "task")
	case Unread:
	}
	return errors.New("policy is given with no severity, but a policy is named beside the severity \"must\" only")
}

func policyOf(target *Breaking) field {
	return func(path string, value json.RawMessage) error {
		var name Word
		if err := wordOf(&name)(path, value); err != nil {
			return err
		}
		*target = NamedPolicy{Name: name}
		return nil
	}
}
