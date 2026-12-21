package change

import (
	"encoding/json"
	"fmt"
)

type Guiding struct {
	Threads UnopenedThreads
	Change  Span
	Noted   Noted
	Guide   Guide
	Showing Showing
}

func (g Guiding) MarshalJSON() ([]byte, error) {
	prompt := fmt.Sprintf("Guide the human through the change, `git diff %s %s`, given as the \"change\" beside this prompt. Read the \"decisions\" beside it, whose \"why\" and \"why_not\" say why the change is made so and not otherwise, and the \"findings\" of the agent review, each with how it was settled.\n\n%s%s\n\nBring what the human says into the threads with `aoni answer`: a comment on lines of the change opens a thread, and an answer in a thread goes on in it. Reply in every thread whose last entry is the human's with `aoni review --reply <thread>`.\n", g.Change.From, g.Change.To, g.Guide, g.Showing)
	return json.Marshal(struct {
		State     HumanReview    `json:"state"`
		Action    Action         `json:"action"`
		Threads   []ListedThread `json:"threads"`
		Tasks     []ListedTask   `json:"tasks"`
		Change    Span           `json:"change"`
		Findings  []Listed       `json:"findings"`
		Decisions Decided        `json:"decisions"`
		Prompt    string         `json:"prompt"`
	}{State: HumanReview{}, Action: GuideHuman{}, Threads: g.Threads.Listing(), Tasks: g.Threads.Tasks(), Change: g.Change, Findings: g.Noted.Findings, Decisions: g.Noted.Decided, Prompt: prompt})
}
