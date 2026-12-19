//go:build small

package change

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
)

func TestParseTimekeeping(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     Timekeeping
		wantErr  string
	}{
		{name: "when ParseTimekeeping with no settings then returns the times and counts of shampoo", settings: "", want: Timekeeping{Sizes: TestSizes{Small: 60 * time.Second, Medium: 300 * time.Second, Large: 900 * time.Second}, Budget: TimeCount{Violations: 2, Runs: 20}, Stop: TimeCount{Violations: 2, Runs: 5}}, wantErr: `<nil>`},
		{name: "when ParseTimekeeping with the time of each size beside other keys then returns them ignoring the others", settings: "[orchestrator]\nmerge = 1\n\n[test-sizes.small]\nmax-seconds = 1\nother = \"x\"\n\n[test-sizes.medium]\nmax-seconds = 2\n\n[test-sizes.large]\nmax-seconds = 3\n", want: Timekeeping{Sizes: TestSizes{Small: 1 * time.Second, Medium: 2 * time.Second, Large: 3 * time.Second}, Budget: TimeCount{Violations: 2, Runs: 20}, Stop: TimeCount{Violations: 2, Runs: 5}}, wantErr: `<nil>`},
		{name: "when ParseTimekeeping with a size without max-seconds then returns its time of shampoo", settings: "[test-sizes.medium]\n", want: Timekeeping{Sizes: TestSizes{Small: 60 * time.Second, Medium: 300 * time.Second, Large: 900 * time.Second}, Budget: TimeCount{Violations: 2, Runs: 20}, Stop: TimeCount{Violations: 2, Runs: 5}}, wantErr: `<nil>`},
		{name: "when ParseTimekeeping with both counts inline then returns them", settings: "[time-budget]\nbudget = { violations = 3, runs = 10 }\nstop = { violations = 1, runs = 1 }\n", want: Timekeeping{Sizes: TestSizes{Small: 60 * time.Second, Medium: 300 * time.Second, Large: 900 * time.Second}, Budget: TimeCount{Violations: 3, Runs: 10}, Stop: TimeCount{Violations: 1, Runs: 1}}, wantErr: `<nil>`},
		{name: "when ParseTimekeeping with a stop of violations alone then returns the runs of the default stop", settings: "time-budget.stop = { violations = 1 }\n", want: Timekeeping{Sizes: TestSizes{Small: 60 * time.Second, Medium: 300 * time.Second, Large: 900 * time.Second}, Budget: TimeCount{Violations: 2, Runs: 20}, Stop: TimeCount{Violations: 1, Runs: 5}}, wantErr: `<nil>`},
		{name: "when ParseTimekeeping with a budget of runs alone then returns the violations of the default budget", settings: "time-budget.budget = { runs = 4 }\n", want: Timekeeping{Sizes: TestSizes{Small: 60 * time.Second, Medium: 300 * time.Second, Large: 900 * time.Second}, Budget: TimeCount{Violations: 2, Runs: 4}, Stop: TimeCount{Violations: 2, Runs: 5}}, wantErr: `<nil>`},
		{name: "when ParseTimekeeping with settings that are not TOML then returns an error", settings: "[test-sizes\n", wantErr: `.shampoo/settings.toml is not TOML, so neither [test-sizes] nor [time-budget] can be read: `},
		{name: "when ParseTimekeeping with a max-seconds of zero then returns an error naming its size", settings: "test-sizes.small.max-seconds = 0\n", wantErr: `[test-sizes.small] max-seconds of .shampoo/settings.toml is 0, not a positive integer`},
		{name: "when ParseTimekeeping with a max-seconds that is a float then returns an error naming its size", settings: "test-sizes.large.max-seconds = 1.5\n", wantErr: `[test-sizes.large] max-seconds of .shampoo/settings.toml is 1.5, not a positive integer`},
		{name: "when ParseTimekeeping with a size other than the three then returns an error naming it", settings: "test-sizes.tiny.max-seconds = 1\n", wantErr: `[test-sizes.tiny] of .shampoo/settings.toml is not small, medium or large`},
		{name: "when ParseTimekeeping with a size that is not a table then returns an error naming it", settings: "test-sizes.small = 1\n", wantErr: `[test-sizes.small] of .shampoo/settings.toml is not a table`},
		{name: "when ParseTimekeeping with test-sizes that is not a table then returns an error", settings: "test-sizes = 3\n", wantErr: `[test-sizes] of .shampoo/settings.toml is not a table`},
		{name: "when ParseTimekeeping with time-budget that is not a table then returns an error", settings: "time-budget = 3\n", wantErr: `[time-budget] of .shampoo/settings.toml is not a table`},
		{name: "when ParseTimekeeping with a count that is not a table then returns an error naming it", settings: "time-budget.stop = 3\n", wantErr: `[time-budget] stop of .shampoo/settings.toml is not a table of violations and runs`},
		{name: "when ParseTimekeeping with violations that are a string then returns an error naming them", settings: "time-budget.stop = { violations = \"1\", runs = 5 }\n", wantErr: `[time-budget] stop.violations of .shampoo/settings.toml is "1", not an integer`},
		{name: "when ParseTimekeeping with runs that are a float then returns an error naming them", settings: "time-budget.budget = { violations = 1, runs = 2.5 }\n", wantErr: `[time-budget] budget.runs of .shampoo/settings.toml is 2.5, not an integer`},
		{name: "when ParseTimekeeping with no violations then returns an error naming the count", settings: "time-budget.stop = { violations = 0, runs = 5 }\n", wantErr: `[time-budget] stop of .shampoo/settings.toml is 0 in the latest 5 runs, but runs must be at least 1 and violations from 1 to runs`},
		{name: "when ParseTimekeeping with violations above the runs then returns an error naming the count", settings: "time-budget.stop = { violations = 6, runs = 5 }\n", wantErr: `[time-budget] stop of .shampoo/settings.toml is 6 in the latest 5 runs, but runs must be at least 1 and violations from 1 to runs`},
		{name: "when ParseTimekeeping with no runs then returns an error naming the count", settings: "time-budget.budget = { violations = 1, runs = 0 }\n", wantErr: `[time-budget] budget of .shampoo/settings.toml is 1 in the latest 0 runs, but runs must be at least 1 and violations from 1 to runs`},
		{name: "when ParseTimekeeping with runs below the default violations then returns an error naming the count", settings: "time-budget.stop = { runs = 1 }\n", wantErr: `[time-budget] stop of .shampoo/settings.toml is 2 in the latest 1 runs, but runs must be at least 1 and violations from 1 to runs`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got, err := ParseTimekeeping(settings)

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
