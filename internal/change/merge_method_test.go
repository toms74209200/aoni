//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseMergeMethod(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     MergeMethod
		wantErr  string
	}{
		{name: "when ParseMergeMethod with no settings then returns MergeCommit", settings: "", want: MergeCommit{}, wantErr: `<nil>`},
		{name: "when ParseMergeMethod with an orchestrator without merge then returns MergeCommit", settings: "[orchestrator]\ntasks = \".shampoo/tasks.md\"\n", want: MergeCommit{}, wantErr: `<nil>`},
		{name: "when ParseMergeMethod with merge then returns MergeCommit", settings: "[orchestrator]\nmerge = \"merge\"\n", want: MergeCommit{}, wantErr: `<nil>`},
		{name: "when ParseMergeMethod with squash then returns SquashMerge", settings: "[orchestrator]\nmerge = \"squash\"\n", want: SquashMerge{}, wantErr: `<nil>`},
		{name: "when ParseMergeMethod with rebase then returns RebaseMerge", settings: "[orchestrator]\nmerge = \"rebase\"\n", want: RebaseMerge{}, wantErr: `<nil>`},
		{name: "when ParseMergeMethod with an inline orchestrator then returns its method", settings: "orchestrator = { merge = \"squash\" }\n", want: SquashMerge{}, wantErr: `<nil>`},
		{name: "when ParseMergeMethod with other keys of any type then returns the method ignoring them", settings: "[orchestrator]\nmerge = \"rebase\"\nmax-wait-minutes = 60.5\n\n[time-budget]\nbudget = { violations = 2, runs = 20 }\n", want: RebaseMerge{}, wantErr: `<nil>`},
		{name: "when ParseMergeMethod with a method of none of the three then returns an error naming it", settings: "[orchestrator]\nmerge = \"fast-forward\"\n", want: nil, wantErr: `[orchestrator] merge "fast-forward" of .shampoo/settings.toml is not merge, squash or rebase`},
		{name: "when ParseMergeMethod with a method in another case then returns an error naming it", settings: "[orchestrator]\nmerge = \"Squash\"\n", want: nil, wantErr: `[orchestrator] merge "Squash" of .shampoo/settings.toml is not merge, squash or rebase`},
		{name: "when ParseMergeMethod with settings that are not TOML then returns an error", settings: "[orchestrator\nmerge = \"squash\"\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseMergeMethod with a method that is an integer then returns an error", settings: "[orchestrator]\nmerge = 1\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseMergeMethod with a method that is a boolean then returns an error", settings: "[orchestrator]\nmerge = true\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseMergeMethod with a method that is an array then returns an error", settings: "[orchestrator]\nmerge = [\"squash\"]\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseMergeMethod with an orchestrator that is a string then returns an error", settings: "orchestrator = \"squash\"\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseMergeMethod with an orchestrator that is an integer then returns an error", settings: "orchestrator = 1\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
		{name: "when ParseMergeMethod with an orchestrator that is an array of tables then returns an error", settings: "orchestrator = [{ merge = \"squash\" }]\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMergeMethod([]byte(tt.settings))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestMergeMethodMarshalText(t *testing.T) {
	tests := []struct {
		name   string
		method MergeMethod
		want   string
	}{
		{name: "when MarshalText with MergeCommit then returns merge", method: MergeCommit{}, want: "merge"},
		{name: "when MarshalText with SquashMerge then returns squash", method: SquashMerge{}, want: "squash"},
		{name: "when MarshalText with RebaseMerge then returns rebase", method: RebaseMerge{}, want: "rebase"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.method.MarshalText()

			if string(got) != tt.want || err != nil {
				t.Errorf("got %q, %v, want %q, <nil>", got, err, tt.want)
			}
		})
	}
}
