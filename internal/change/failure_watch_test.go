//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestParseFailureWatch(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     FailureWatch
		wantErr  string
	}{
		{name: "when ParseFailureWatch with no settings then returns the workflow failures unwatched", settings: "", want: Unwatched{}, wantErr: `<nil>`},
		{name: "when ParseFailureWatch with other tables only then returns the workflow failures unwatched", settings: "[time-budget]\nstop = { violations = 1, runs = 1 }\n", want: Unwatched{}, wantErr: `<nil>`},
		{name: "when ParseFailureWatch with an empty table then returns the counts of shampoo", settings: "[workflow-failure]\n", want: Watched{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}, wantErr: `<nil>`},
		{name: "when ParseFailureWatch with both counts then returns them", settings: "[workflow-failure]\nbudget = { violations = 1, runs = 20 }\nstop = { violations = 1, runs = 1 }\nother = 3\n", want: Watched{Budget: RuleCount{Violations: 1, Runs: 20}, Stop: RuleCount{Violations: 1, Runs: 1}}, wantErr: `<nil>`},
		{name: "when ParseFailureWatch with a stop of runs alone then returns the violations of the default stop", settings: "workflow-failure.stop = { runs = 5 }\n", want: Watched{Budget: RuleCount{Violations: 2, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}, wantErr: `<nil>`},
		{name: "when ParseFailureWatch with a budget of violations alone then returns the runs of the default budget", settings: "workflow-failure.budget = { violations = 5 }\n", want: Watched{Budget: RuleCount{Violations: 5, Runs: 20}, Stop: RuleCount{Violations: 2, Runs: 5}}, wantErr: `<nil>`},
		{name: "when ParseFailureWatch with settings that are not TOML then returns an error", settings: "[workflow-failure\n", wantErr: `.shampoo/settings.toml is not TOML, so [workflow-failure] cannot be read: `},
		{name: "when ParseFailureWatch with a workflow-failure that is not a table then returns an error", settings: "workflow-failure = 3\n", wantErr: `[workflow-failure] of .shampoo/settings.toml is 3, not a table`},
		{name: "when ParseFailureWatch with a stop that is not a table then returns an error", settings: "workflow-failure.stop = 3\n", wantErr: `[workflow-failure] stop of .shampoo/settings.toml is 3, not a table of violations and runs`},
		{name: "when ParseFailureWatch with a stop of no violation then returns an error", settings: "workflow-failure.stop = { violations = 0, runs = 5 }\n", wantErr: `[workflow-failure] stop of .shampoo/settings.toml is 0 in the latest 5 runs, but runs must be at least 1 and violations from 1 to runs`},
		{name: "when ParseFailureWatch with a stop of more violations than runs then returns an error", settings: "workflow-failure.stop = { violations = 6, runs = 5 }\n", wantErr: `[workflow-failure] stop of .shampoo/settings.toml is 6 in the latest 5 runs, but runs must be at least 1 and violations from 1 to runs`},
		{name: "when ParseFailureWatch with a budget of no run then returns an error", settings: "workflow-failure.budget = { violations = 1, runs = 0 }\n", wantErr: `[workflow-failure] budget of .shampoo/settings.toml is 1 in the latest 0 runs, but runs must be at least 1 and violations from 1 to runs`},
		{name: "when ParseFailureWatch with violations that are a string then returns an error", settings: "workflow-failure.stop = { violations = \"1\", runs = 5 }\n", wantErr: `[workflow-failure] stop.violations of .shampoo/settings.toml is "1", not an integer`},
		{name: "when ParseFailureWatch with a stop of fewer runs than its default violations then returns an error", settings: "workflow-failure.stop = { runs = 1 }\n", wantErr: `[workflow-failure] stop of .shampoo/settings.toml is 2 in the latest 1 runs, but runs must be at least 1 and violations from 1 to runs`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got, err := ParseFailureWatch(settings)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
