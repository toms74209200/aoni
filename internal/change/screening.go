package change

import (
	"errors"
	"fmt"
	"strings"
)

//sumtype:decl
type Screening interface {
	screening()
}

type NoScreen struct{}

type ScreenSet struct {
	Command Command
}

type ScreenMisset struct {
	Err error
}

func (NoScreen) screening()     {}
func (ScreenSet) screening()    {}
func (ScreenMisset) screening() {}

func ParseScreening(settings SettingsFile) Screening {
	var screen any
	if err := settings.decode("screen", &screen); err != nil {
		return ScreenMisset{Err: fmt.Errorf(".shampoo/settings.toml is not TOML, so [screen] cannot be read from it: %w", err)}
	}
	switch s := screen.(type) {
	case nil:
		return NoScreen{}
	case map[string]any:
		if command, text := s["command"].(string); text && strings.TrimSpace(command) != "" {
			return ScreenSet{Command: Command(command)}
		}
	}
	return ScreenMisset{Err: errors.New("[screen] of .shampoo/settings.toml is not a table whose command is a string that is not blank")}
}
