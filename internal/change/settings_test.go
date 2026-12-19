//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
)

func TestParseSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     Settings
		wantErr  string
	}{
		{name: "when ParseSettings with no settings then returns MergeCommit waiting 60 minutes", settings: "", want: Settings{Merge: MergeCommit{}, MaxWait: MaxWait(60 * time.Minute)}, wantErr: `<nil>`},
		{name: "when ParseSettings with an orchestrator without merge then returns MergeCommit waiting 60 minutes", settings: "[orchestrator]\ntasks = \".shampoo/tasks.md\"\n", want: Settings{Merge: MergeCommit{}, MaxWait: MaxWait(60 * time.Minute)}, wantErr: `<nil>`},
		{name: "when ParseSettings with merge then returns MergeCommit waiting 60 minutes", settings: "[orchestrator]\nmerge = \"merge\"\n", want: Settings{Merge: MergeCommit{}, MaxWait: MaxWait(60 * time.Minute)}, wantErr: `<nil>`},
		{name: "when ParseSettings with squash then returns SquashMerge", settings: "[orchestrator]\nmerge = \"squash\"\n", want: Settings{Merge: SquashMerge{}, MaxWait: MaxWait(60 * time.Minute)}, wantErr: `<nil>`},
		{name: "when ParseSettings with rebase then returns RebaseMerge", settings: "[orchestrator]\nmerge = \"rebase\"\n", want: Settings{Merge: RebaseMerge{}, MaxWait: MaxWait(60 * time.Minute)}, wantErr: `<nil>`},
		{name: "when ParseSettings with an inline orchestrator then returns its method", settings: "orchestrator = { merge = \"squash\" }\n", want: Settings{Merge: SquashMerge{}, MaxWait: MaxWait(60 * time.Minute)}, wantErr: `<nil>`},
		{name: "when ParseSettings with other keys of any type then returns the method ignoring them", settings: "[orchestrator]\nmerge = \"rebase\"\ntasks = 1\n\n[time-budget]\nbudget = { violations = 2, runs = 20 }\n", want: Settings{Merge: RebaseMerge{}, MaxWait: MaxWait(60 * time.Minute)}, wantErr: `<nil>`},
		{name: "when ParseSettings with a method of none of the three then returns an error naming it", settings: "[orchestrator]\nmerge = \"fast-forward\"\n", want: Settings{}, wantErr: `[orchestrator] merge "fast-forward" of .shampoo/settings.toml is not merge, squash or rebase`},
		{name: "when ParseSettings with a method in another case then returns an error naming it", settings: "[orchestrator]\nmerge = \"Squash\"\n", want: Settings{}, wantErr: `[orchestrator] merge "Squash" of .shampoo/settings.toml is not merge, squash or rebase`},
		{name: "when ParseSettings with settings that are not TOML then returns an error", settings: "[orchestrator\nmerge = \"squash\"\n", want: Settings{}, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseSettings with a method that is an integer then returns an error", settings: "[orchestrator]\nmerge = 1\n", want: Settings{}, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseSettings with a method that is a boolean then returns an error", settings: "[orchestrator]\nmerge = true\n", want: Settings{}, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseSettings with a method that is an array then returns an error", settings: "[orchestrator]\nmerge = [\"squash\"]\n", want: Settings{}, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseSettings with an orchestrator that is a string then returns an error", settings: "orchestrator = \"squash\"\n", want: Settings{}, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseSettings with an orchestrator that is an integer then returns an error", settings: "orchestrator = 1\n", want: Settings{}, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseSettings with an orchestrator that is an array of tables then returns an error", settings: "orchestrator = [{ merge = \"squash\" }]\n", want: Settings{}, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseSettings with a maximum wait then returns it in minutes", settings: "[orchestrator]\nmax-wait-minutes = 30\n", want: Settings{Merge: MergeCommit{}, MaxWait: MaxWait(30 * time.Minute)}, wantErr: `<nil>`},
		{name: "when ParseSettings with a maximum wait of zero then returns no wait", settings: "[orchestrator]\nmax-wait-minutes = 0\n", want: Settings{Merge: MergeCommit{}, MaxWait: MaxWait(0)}, wantErr: `<nil>`},
		{name: "when ParseSettings with a negative maximum wait then returns an error naming it", settings: "[orchestrator]\nmax-wait-minutes = -1\n", want: Settings{}, wantErr: `[orchestrator] max-wait-minutes -1 of .shampoo/settings.toml is negative`},
		{name: "when ParseSettings with a maximum wait that is a string then returns an error", settings: "[orchestrator]\nmax-wait-minutes = \"60\"\n", want: Settings{}, wantErr: `[orchestrator] max-wait-minutes of .shampoo/settings.toml is not an integer`},
		{name: "when ParseSettings with a maximum wait that is a float with a fraction then returns an error", settings: "[orchestrator]\nmax-wait-minutes = 60.5\n", want: Settings{}, wantErr: `[orchestrator] max-wait-minutes of .shampoo/settings.toml is not an integer`},
		{name: "when ParseSettings with a maximum wait that is a float without a fraction then returns an error", settings: "[orchestrator]\nmax-wait-minutes = 60.0\n", want: Settings{}, wantErr: `[orchestrator] max-wait-minutes of .shampoo/settings.toml is not an integer`},
		{name: "when ParseSettings with requirements on the review then returns them unchanged", settings: "[state-machine.review.requirements]\nmodel = \"m\"\nturns = 3\n", want: Settings{Merge: MergeCommit{}, MaxWait: MaxWait(60 * time.Minute), Requirements: map[string]any{"model": "m", "turns": int64(3)}}, wantErr: `<nil>`},
		{name: "when ParseSettings with requirements on the review that are a string then returns an error", settings: "[state-machine.review]\nrequirements = \"m\"\n", want: Settings{}, wantErr: `[state-machine.review] requirements of .shampoo/settings.toml is not a table`},
		{name: "when ParseSettings with a review that is a string then returns an error", settings: "[state-machine]\nreview = \"m\"\n", want: Settings{}, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseSettings with a valid maximum wait and an unknown method then returns an error naming the method", settings: "[orchestrator]\nmerge = \"fast-forward\"\nmax-wait-minutes = 30\n", want: Settings{}, wantErr: `[orchestrator] merge "fast-forward" of .shampoo/settings.toml is not merge, squash or rebase`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got, err := ParseSettings(settings)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
