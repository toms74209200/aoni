package change

import "fmt"

//sumtype:decl
type Disputing interface {
	disputing()
}

type Undisputed struct{}

type Dispute struct {
	Reason Word `json:"reason"`
}

type KeptAfterDispute struct{}

func (Undisputed) disputing()       {}
func (Dispute) disputing()          {}
func (KeptAfterDispute) disputing() {}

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
