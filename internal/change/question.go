package change

type Question struct {
	Decision     Word `json:"decision"`
	Alternatives Word `json:"alternatives"`
	Tradeoffs    Word `json:"tradeoffs"`
}

func ParseQuestion(input []byte) (Question, error) {
	var question Question
	if err := parseStrings("question", input, map[string]field{
		"decision":     wordOf(&question.Decision),
		"alternatives": wordOf(&question.Alternatives),
		"tradeoffs":    wordOf(&question.Tradeoffs),
	}); err != nil {
		return Question{}, err
	}
	return question, nil
}
