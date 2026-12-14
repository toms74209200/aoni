package change

type Answer struct {
	Answer string `json:"answer"`
}

func ParseAnswer(input []byte) (Answer, error) {
	var answer Answer
	if err := parseStrings("answer", input, map[string]*string{"answer": &answer.Answer}); err != nil {
		return Answer{}, err
	}
	return answer, nil
}
