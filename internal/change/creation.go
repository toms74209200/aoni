package change

import (
	"fmt"
	"strconv"
	"strings"
)

//sumtype:decl
type Creation interface {
	creation()
}

type Hash string

type Known struct {
	Entry string
	Start Hash
	At    int64
}

type Lost struct{}

func (Known) creation() {}
func (Lost) creation()  {}

func ParseCreation(reflog string, valueBefore func(string) (string, error)) (Creation, error) {
	trimmed := strings.TrimSuffix(reflog, "\n")
	if trimmed == "" {
		return Lost{}, nil
	}
	entries := strings.Split(trimmed, "\n")
	oldest := entries[len(entries)-1]
	_, selected, _ := strings.Cut(oldest, "@{")
	date, entry, _ := strings.Cut(selected, "} ")
	seconds, zone, _ := strings.Cut(date, " ")
	at, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("the reflog entry %q has no time: %w", oldest, err)
	}
	value, err := valueBefore(fmt.Sprintf("%d %s", at-1, zone))
	if err != nil {
		return nil, fmt.Errorf("cannot read the value before the reflog entry %q: %w", oldest, err)
	}
	hash, _, _ := strings.Cut(entry, " ")
	if strings.TrimSuffix(value, "\n") != hash {
		return Lost{}, nil
	}
	return Known{Entry: entry, Start: Hash(hash), At: at}, nil
}
