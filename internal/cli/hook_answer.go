package cli

//sumtype:decl
type hookAnswer interface{ hookAnswer() }

type letting struct{}

type blocking struct{ reason string }

type showing struct{ message string }

func (letting) hookAnswer()  {}
func (blocking) hookAnswer() {}
func (showing) hookAnswer()  {}

type blocked struct {
	Decision          string `json:"decision"`
	Reason            string `json:"reason"`
	FollowupMessage   string `json:"followup_message"`
	AdditionalContext string `json:"additional_context"`
}

func (b blocking) answer() *blocked {
	return &blocked{Decision: "block", Reason: b.reason, FollowupMessage: b.reason, AdditionalContext: b.reason}
}
