package change

import "errors"

//sumtype:decl
type LateMusts interface {
	lateMusts()
}

type RefuseLate struct{}

type AllowLate struct{}

func (RefuseLate) lateMusts() {}
func (AllowLate) lateMusts()  {}

func ParseLateMusts(settings SettingsFile) (LateMusts, error) {
	section, err := parseFindingsSection(settings)
	if err != nil {
		return nil, err
	}
	refused, boolean := section.NoLateMust.(bool)
	if !boolean {
		return nil, errors.New("[state-machine.review.findings] no-late-must of .shampoo/settings.toml is not a boolean")
	}
	return map[bool]LateMusts{true: RefuseLate{}, false: AllowLate{}}[refused], nil
}
