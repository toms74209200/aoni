package change

import (
	"errors"
	"fmt"

	"github.com/BurntSushi/toml"
)

//sumtype:decl
type LateMusts interface {
	lateMusts()
}

type RefuseLate struct{}

type AllowLate struct{}

func (RefuseLate) lateMusts() {}
func (AllowLate) lateMusts()  {}

func ParseLateMusts(settings []byte) (LateMusts, error) {
	var fields struct {
		StateMachine struct {
			Review struct {
				Findings struct {
					NoLateMust any `toml:"no-late-must"`
				} `toml:"findings"`
			} `toml:"review"`
		} `toml:"state-machine"`
	}
	fields.StateMachine.Review.Findings.NoLateMust = true
	if _, err := toml.Decode(string(settings), &fields); err != nil {
		return nil, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review.findings] a table: %w", err)
	}
	refused, boolean := fields.StateMachine.Review.Findings.NoLateMust.(bool)
	if !boolean {
		return nil, errors.New("[state-machine.review.findings] no-late-must of .shampoo/settings.toml is not a boolean")
	}
	return map[bool]LateMusts{true: RefuseLate{}, false: AllowLate{}}[refused], nil
}
