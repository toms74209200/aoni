package change

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

type findingsSection struct {
	NoLateMust       any `toml:"no-late-must"`
	MaxCommentLength any `toml:"max-comment-length"`
}

func parseFindingsSection(settings []byte) (findingsSection, error) {
	var fields struct {
		StateMachine struct {
			Review struct {
				Findings findingsSection `toml:"findings"`
			} `toml:"review"`
		} `toml:"state-machine"`
	}
	fields.StateMachine.Review.Findings = findingsSection{NoLateMust: true, MaxCommentLength: int64(500)}
	if _, err := toml.Decode(string(settings), &fields); err != nil {
		return findingsSection{}, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review.findings] a table: %w", err)
	}
	return fields.StateMachine.Review.Findings, nil
}
