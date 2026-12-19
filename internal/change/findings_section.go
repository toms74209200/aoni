package change

import "fmt"

type findingsSection struct {
	NoLateMust       any `toml:"no-late-must"`
	MaxCommentLength any `toml:"max-comment-length"`
}

func parseFindingsSection(settings SettingsFile) (findingsSection, error) {
	var fields struct {
		StateMachine struct {
			Review struct {
				Findings findingsSection `toml:"findings"`
			} `toml:"review"`
		}
	}
	fields.StateMachine.Review.Findings = findingsSection{NoLateMust: true, MaxCommentLength: int64(500)}
	if err := settings.decode("state-machine", &fields.StateMachine); err != nil {
		return findingsSection{}, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review.findings] a table: %w", err)
	}
	return fields.StateMachine.Review.Findings, nil
}
