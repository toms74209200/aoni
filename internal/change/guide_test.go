//go:build small

package change

import (
	"fmt"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestParseGuide(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     Guide
		wantErr  string
	}{
		{name: "when ParseGuide with no settings then returns the default guide", settings: "", want: "Give the human an overview of the change: what changed, why, and the order to read it in.\nDraw the structure or the flow the change touches.\nPoint to where the change departs from the decisions and where it carries risk.\nShow the change in a form the human can comment on.", wantErr: `<nil>`},
		{name: "when ParseGuide with a human-review table without the guide then returns the default guide", settings: "[state-machine.human-review]\ntool = \"difit\"\n", want: "Give the human an overview of the change: what changed, why, and the order to read it in.\nDraw the structure or the flow the change touches.\nPoint to where the change departs from the decisions and where it carries risk.\nShow the change in a form the human can comment on.", wantErr: `<nil>`},
		{name: "when ParseGuide with the guide beside other keys then returns it ignoring the others", settings: "[state-machine.review]\nseverities = [\"must\"]\n\n[state-machine.human-review]\ntool = \"difit\"\nguide = \"Open difit\"\n", want: "Open difit", wantErr: `<nil>`},
		{name: "when ParseGuide with the guide in an inline table then returns it", settings: "state-machine = { human-review = { guide = \"Open difit\" } }\n", want: "Open difit", wantErr: `<nil>`},
		{name: "when ParseGuide with settings that are not TOML then returns an error", settings: "[state-machine.human-review\n", wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.human-review] a table`},
		{name: "when ParseGuide with a human-review that is a string then returns an error", settings: "state-machine.human-review = \"difit\"\n", wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.human-review] a table`},
		{name: "when ParseGuide with a guide that is a list then returns an error", settings: "state-machine.human-review.guide = [\"difit\"]\n", wantErr: `[state-machine.human-review] guide of .shampoo/settings.toml is not a string`},
		{name: "when ParseGuide with an empty guide then returns an error", settings: "state-machine.human-review.guide = \"\"\n", wantErr: `[state-machine.human-review] guide of .shampoo/settings.toml is empty or only white space`},
		{name: "when ParseGuide with a guide of white space Unicode counts then returns an error", settings: "state-machine.human-review.guide = \" \\t\\n\\u00a0\\u2003\\u3000\"\n", wantErr: `[state-machine.human-review] guide of .shampoo/settings.toml is empty or only white space`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got, err := ParseGuide(settings)

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
