//go:build small

package change

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestParseSettingsFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "when ParseSettingsFile with no content then returns tables of no key", content: "", want: "change.settingsTables []"},
		{name: "when ParseSettingsFile with top-level tables then returns each of them by its key", content: "[orchestrator]\nmerge = 1\n\n[state-machine.harness-repair]\nmax-failed-attempts = 1\n", want: "change.settingsTables [orchestrator state-machine]"},
		{name: "when ParseSettingsFile with a bad value under a key then returns the tables undecoded", content: "test-sizes = \"small\"\n", want: "change.settingsTables [test-sizes]"},
		{name: "when ParseSettingsFile with content that is not TOML then returns the syntax error", content: "[state-machine\n", want: "change.settingsNotTOML toml: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseSettingsFile([]byte(tt.content))

			var shown string
			switch file := got.(type) {
			case settingsTables:
				keys := []settingsKey{}
				for key := range file.keys {
					keys = append(keys, key)
				}
				slices.Sort(keys)
				shown = fmt.Sprint(reflect.TypeOf(file), keys)
			case settingsNotTOML:
				shown = fmt.Sprint(reflect.TypeOf(file), file.err)
			}
			if !strings.HasPrefix(shown, tt.want) {
				t.Errorf("got %s, want %s", shown, tt.want)
			}
		})
	}
}
