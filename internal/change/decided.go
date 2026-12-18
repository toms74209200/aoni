package change

type Decided struct {
	Decisions
	Answers []DecidedAnswer `json:"answers"`
}

type DecidedAnswer struct {
	Question
	Answer Word `json:"answer"`
}
