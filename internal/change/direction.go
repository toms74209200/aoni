package change

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

//sumtype:decl
type Choice interface {
	choice()
}

type Redirect struct{}

type Rescope struct{}

type Abandon struct{}

func (Redirect) choice() {}
func (Rescope) choice()  {}
func (Abandon) choice()  {}

type Direction struct {
	Answer Answer
	Choice Choice
}

const (
	choiceKey = "choice"
	rescope   = "rescope"
	abandon   = "abandon"
)

var choices = map[string]Choice{rescope: Rescope{}, abandon: Abandon{}}

func (d Direction) MarshalJSON() ([]byte, error) {
	chosen := func(name string) ([]byte, error) {
		return json.Marshal(struct {
			Answer
			Choice string `json:"choice"`
		}{Answer: d.Answer, Choice: name})
	}
	switch d.Choice.(type) {
	case Redirect:
		return json.Marshal(d.Answer)
	case Rescope:
		return chosen(rescope)
	case Abandon:
		return chosen(abandon)
	}
	return nil, fmt.Errorf("the direction holds no choice: %v", d.Choice)
}

func ParseDirection(input []byte) (Direction, error) {
	fields, err := parseFields("answer", input)
	if err != nil {
		return Direction{}, err
	}
	rest := maps.Clone(fields)
	delete(rest, choiceKey)
	answer, err := answerOf(rest)
	if err != nil {
		return Direction{}, err
	}
	choice, err := parseChoice(fields[choiceKey])
	if err != nil {
		return Direction{}, err
	}
	return Direction{Answer: answer, Choice: choice}, nil
}

func ParseAbandon(input []byte) (Direction, error) {
	direction, err := ParseDirection(input)
	if err != nil {
		return Direction{}, err
	}
	switch direction.Choice.(type) {
	case Abandon:
		return direction, nil
	case Redirect, Rescope:
	}
	return Direction{}, fmt.Errorf("the change is in HumanReview, where aoni answer takes only an answer whose %q is %q", choiceKey, abandon)
}

func parseChoice(value json.RawMessage) (Choice, error) {
	if value == nil {
		return Redirect{}, nil
	}
	var name *string
	if err := json.Unmarshal(value, &name); err != nil || name == nil {
		return nil, fmt.Errorf("the %q of the answer is not a string: %s", choiceKey, value)
	}
	choice, known := choices[*name]
	if !known {
		named := []string{}
		for _, name := range slices.Sorted(maps.Keys(choices)) {
			named = append(named, fmt.Sprintf("%q", name))
		}
		return nil, fmt.Errorf("the %q of the answer is %s, which is not one of %s", choiceKey, value, strings.Join(named, ", "))
	}
	return choice, nil
}
