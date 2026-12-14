package change

type Question struct {
	Decision     string `json:"decision"`
	Alternatives string `json:"alternatives"`
	Tradeoffs    string `json:"tradeoffs"`
}

func ParseQuestion(input []byte) (Question, error) {
	var question Question
	if err := parseStrings("question", input, map[string]*string{
		"decision":     &question.Decision,
		"alternatives": &question.Alternatives,
		"tradeoffs":    &question.Tradeoffs,
	}); err != nil {
		return Question{}, err
	}
	return question, nil
}
