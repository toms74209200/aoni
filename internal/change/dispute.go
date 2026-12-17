package change

import "fmt"

type Dispute struct {
	Reason Word `json:"reason"`
}

func ParseDispute(input []byte) (Dispute, error) {
	fields, err := parseFields("dispute", input)
	if err != nil {
		return Dispute{}, err
	}
	var dispute Dispute
	if err := parseObject("the dispute", "", "a dispute", fields, map[string]field{
		"reason": wordOf(&dispute.Reason),
	}); err != nil {
		return Dispute{}, fmt.Errorf("%w; a dispute is {\"reason\": \"...\"}", err)
	}
	return dispute, nil
}
