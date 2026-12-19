//go:build small

package change

import (
	"fmt"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestParseLateMusts(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     LateMusts
		wantErr  string
	}{
		{name: "when ParseLateMusts with no settings then returns that late must findings are refused", settings: "", want: RefuseLate{}, wantErr: `<nil>`},
		{name: "when ParseLateMusts with a findings table without the key then returns that late must findings are refused", settings: "[state-machine.review.findings]\n", want: RefuseLate{}, wantErr: `<nil>`},
		{name: "when ParseLateMusts with no-late-must true beside other keys then returns that late must findings are refused", settings: "[orchestrator]\nmerge = 1\n\n[state-machine.review]\nmax-reviews = 3\n\n[state-machine.review.findings]\nno-late-must = true\n", want: RefuseLate{}, wantErr: `<nil>`},
		{name: "when ParseLateMusts with no-late-must false then returns that late must findings are allowed", settings: "state-machine.review.findings.no-late-must = false\n", want: AllowLate{}, wantErr: `<nil>`},
		{name: "when ParseLateMusts with an inline no-late-must false then returns that late must findings are allowed", settings: "state-machine = { review = { findings = { no-late-must = false } } }\n", want: AllowLate{}, wantErr: `<nil>`},
		{name: "when ParseLateMusts with settings that are not TOML then returns an error", settings: "[state-machine.review.findings\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review.findings] a table: `},
		{name: "when ParseLateMusts with findings that are an integer then returns an error", settings: "state-machine.review.findings = 3\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review.findings] a table: `},
		{name: "when ParseLateMusts with a no-late-must that is a string then returns an error", settings: "state-machine.review.findings.no-late-must = \"false\"\n", want: nil, wantErr: `[state-machine.review.findings] no-late-must of .shampoo/settings.toml is not a boolean`},
		{name: "when ParseLateMusts with a no-late-must that is an integer then returns an error", settings: "state-machine.review.findings.no-late-must = 0\n", want: nil, wantErr: `[state-machine.review.findings] no-late-must of .shampoo/settings.toml is not a boolean`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got, err := ParseLateMusts(settings)

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
