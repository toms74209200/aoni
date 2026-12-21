package change

type Opening struct {
	Decisions
	Answers  []DecidedAnswer  `json:"answers"`
	Approval RecordedApproval `json:"approval"`
}

const OpeningPrompt = "Write the \"decisions\" beside this prompt into the body of the pull request, in your own words, for a reader of the pull request who was not in the session: what was decided, why, and why not the alternatives. That is the agreed decisions with their \"why\" and \"why_not\", and each of the \"answers\" with its \"alternatives\" and \"tradeoffs\". State who approved the change as \"decisions\".\"approval\" tells it by its \"by\", and, for an approval by the rules, the rules its \"rules\" names; with no \"by\", the approver is not recorded. Quote no words of the human, the \"answer\" of a question among them, but state what was decided. Include nothing that only the session should see.\n"
