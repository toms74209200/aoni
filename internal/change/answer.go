package change

import "encoding/json"

type Answer struct {
	Answer string `json:"answer"`
}

func ParseAnswer(input []byte) (Answer, error) {
	fields, err := parseFields("answer", input)
	if err != nil {
		return Answer{}, err
	}
	return answerOf(fields)
}

func answerOf(fields map[string]json.RawMessage) (Answer, error) {
	var answer Answer
	if err := stringsOf("answer", fields, map[string]*string{"answer": &answer.Answer}); err != nil {
		return Answer{}, err
	}
	return answer, nil
}
