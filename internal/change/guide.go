package change

import (
	"errors"
	"fmt"
	"strings"
)

type Guide string

const defaultGuide Guide = "Give the human an overview of the change: what changed, why, and the order to read it in.\nDraw the structure or the flow the change touches.\nPoint to where the change departs from the decisions and where it carries risk.\nShow the change in a form the human can comment on."

func ParseGuide(settings SettingsFile) (Guide, error) {
	var fields struct {
		StateMachine struct {
			HumanReview struct {
				Guide any `toml:"guide"`
			} `toml:"human-review"`
		}
	}
	fields.StateMachine.HumanReview.Guide = string(defaultGuide)
	if err := settings.decode("state-machine", &fields.StateMachine); err != nil {
		return "", fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.human-review] a table: %w", err)
	}
	guide, text := fields.StateMachine.HumanReview.Guide.(string)
	if !text {
		return "", errors.New("[state-machine.human-review] guide of .shampoo/settings.toml is not a string")
	}
	if strings.TrimSpace(guide) == "" {
		return "", errors.New("[state-machine.human-review] guide of .shampoo/settings.toml is empty or only white space")
	}
	return Guide(guide), nil
}
