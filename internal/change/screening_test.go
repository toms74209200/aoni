//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/BurntSushi/toml"
)

func TestParseScreening(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     Screening
	}{
		{name: "when ParseScreening with no settings then returns NoScreen", settings: "", want: NoScreen{}},
		{name: "when ParseScreening with settings of no screen then returns NoScreen", settings: "[orchestrator]\nmerge = \"squash\"\n", want: NoScreen{}},
		{name: "when ParseScreening with a screen as a header then returns its command", settings: "[screen]\ncommand = \"npx difit\"\n", want: ScreenSet{Command: "npx difit"}},
		{name: "when ParseScreening with a screen as an inline table then returns its command", settings: "screen = { command = \"difit\" }\n", want: ScreenSet{Command: "difit"}},
		{name: "when ParseScreening with a screen beside other keys then returns its command ignoring them", settings: "[screen]\ncommand = \"difit\"\nport = 1\n", want: ScreenSet{Command: "difit"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got := ParseScreening(settings)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseScreeningMisset(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		wantErr  string
	}{
		{name: "when ParseScreening with a screen that is a string then returns ScreenMisset naming [screen]", settings: "screen = \"difit\"\n", wantErr: "[screen] of .shampoo/settings.toml is not a table whose command is a string that is not blank"},
		{name: "when ParseScreening with a command that is an integer then returns ScreenMisset naming [screen]", settings: "screen = { command = 1 }\n", wantErr: "[screen] of .shampoo/settings.toml is not a table whose command is a string that is not blank"},
		{name: "when ParseScreening with a command that is an array then returns ScreenMisset naming [screen]", settings: "screen = { command = [\"difit\"] }\n", wantErr: "[screen] of .shampoo/settings.toml is not a table whose command is a string that is not blank"},
		{name: "when ParseScreening with an empty command then returns ScreenMisset naming [screen]", settings: "screen = { command = \"\" }\n", wantErr: "[screen] of .shampoo/settings.toml is not a table whose command is a string that is not blank"},
		{name: "when ParseScreening with a command of only white space then returns ScreenMisset naming [screen]", settings: "screen = { command = \" \\t \" }\n", wantErr: "[screen] of .shampoo/settings.toml is not a table whose command is a string that is not blank"},
		{name: "when ParseScreening with a screen without a command then returns ScreenMisset naming [screen]", settings: "[screen]\n", wantErr: "[screen] of .shampoo/settings.toml is not a table whose command is a string that is not blank"},
		{name: "when ParseScreening with settings that are not TOML then returns ScreenMisset naming [screen]", settings: "[screen\ncommand = \"difit\"\n", wantErr: ".shampoo/settings.toml is not TOML, so [screen] cannot be read from it"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got := ParseScreening(settings)

			misset, isMisset := got.(ScreenMisset)
			if !isMisset || !strings.HasPrefix(fmt.Sprint(misset.Err), tt.wantErr) {
				t.Errorf("got %v, want ScreenMisset with %q", got, tt.wantErr)
			}
		})
	}
}

func TestParseScreeningProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseScreening with a command of any text around a letter then returns it", property: func(before string, after string) bool {
			command := before + "d" + after
			content, err := toml.Marshal(map[string]map[string]string{"screen": {"command": command}})
			if err != nil {
				return false
			}
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(string(content), &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got := ParseScreening(settings)
			return reflect.DeepEqual(got, ScreenSet{Command: Command(command)})
		}},
		{name: "when ParseScreening with a command of only white space then returns ScreenMisset", property: func(spaces []uint8) bool {
			command := ""
			for _, space := range spaces {
				command += []string{" ", "\t", "\n", "\r", "\v", "\f", "\u00a0", "\u2003"}[int(space)%8]
			}
			content, err := toml.Marshal(map[string]map[string]string{"screen": {"command": command}})
			if err != nil {
				return false
			}
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(string(content), &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			misset, isMisset := ParseScreening(settings).(ScreenMisset)
			return isMisset && strings.HasPrefix(fmt.Sprint(misset.Err), "[screen] of .shampoo/settings.toml is not a table whose command is a string that is not blank")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
