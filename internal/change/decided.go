package change

import "fmt"

type Decided struct {
	Decisions
	Answers    []DecidedAnswer `json:"answers"`
	Directions []Direction     `json:"directions"`
}

type DecidedAnswer struct {
	Question
	Answer Word `json:"answer"`
}

func ParseDecided(facts Facts, question func(OpenQuestion) LedgerRead, answer func(OpenQuestion) LedgerRead) (Decided, error) {
	directions, err := entries("directions", facts.Directions())
	if err != nil {
		return Decided{}, err
	}
	given, err := directionsOf(directions, facts.Direction)
	if err != nil {
		return Decided{}, err
	}
	scope, err := scopeOf(facts.Decisions(), given, facts.Rescope)
	if err != nil {
		return Decided{}, err
	}
	decided := Decided{Answers: []DecidedAnswer{}, Directions: given}
	switch s := scope.(type) {
	case Unscoped:
		return Decided{}, fmt.Errorf("the ledger is broken: it holds no decisions of Scoping")
	case Scoped:
		decided.Decisions = s.Decisions
	}
	answers, err := entries("answers", facts.Answers())
	if err != nil {
		return Decided{}, err
	}
	for index := range OpenQuestion(answers) {
		asked, err := present(fmt.Sprintf("question %d", index), question(index))
		if err != nil {
			return Decided{}, err
		}
		parsedQuestion, err := ParseQuestion(asked)
		if err != nil {
			return Decided{}, fmt.Errorf("the ledger is broken: the question %d: %w", index, err)
		}
		given, err := present(fmt.Sprintf("answer %d", index), answer(index))
		if err != nil {
			return Decided{}, err
		}
		parsedAnswer, err := ParseAnswer(given)
		if err != nil {
			return Decided{}, fmt.Errorf("the ledger is broken: the answer %d: %w", index, err)
		}
		decided.Answers = append(decided.Answers, DecidedAnswer{Question: parsedQuestion, Answer: parsedAnswer.Answer})
	}
	return decided, nil
}
