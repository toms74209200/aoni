//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/BurntSushi/toml"
)

func TestParseBudget(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		table    BudgetTable
		fallback int64
		want     Budget
		wantErr  string
	}{
		{name: "when ParseBudget with no settings then returns the fallback", settings: "", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 3, wantErr: `<nil>`},
		{name: "when ParseBudget with the table without max-failed-attempts then returns the fallback", settings: "[state-machine.harness-repair]\n", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 3, wantErr: `<nil>`},
		{name: "when ParseBudget with max-failed-attempts beside other keys then returns it ignoring them", settings: "[orchestrator]\nmerge = 1\n\n[state-machine.harness-repair]\nmax-failed-attempts = 1\n", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 1, wantErr: `<nil>`},
		{name: "when ParseBudget with an inline max-failed-attempts of zero then returns no budget", settings: "state-machine = { harness-repair = { max-failed-attempts = 0 } }\n", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 0, wantErr: `<nil>`},
		{name: "when ParseBudget with settings that are not TOML then returns an error", settings: "[state-machine.harness-repair\n", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 0, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.harness-repair] a table`},
		{name: "when ParseBudget with the table that is an integer then returns an error", settings: "state-machine.harness-repair = 3\n", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 0, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.harness-repair] a table`},
		{name: "when ParseBudget with a max-failed-attempts that is a string then returns an error", settings: "state-machine.harness-repair.max-failed-attempts = \"3\"\n", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 0, wantErr: `[state-machine.harness-repair] max-failed-attempts of .shampoo/settings.toml is not an integer`},
		{name: "when ParseBudget with a max-failed-attempts that is a float then returns an error", settings: "state-machine.harness-repair.max-failed-attempts = 1.5\n", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 0, wantErr: `[state-machine.harness-repair] max-failed-attempts of .shampoo/settings.toml is not an integer`},
		{name: "when ParseBudget with a negative max-failed-attempts then returns an error naming it", settings: "state-machine.harness-repair.max-failed-attempts = -1\n", table: BudgetTable{name: "harness-repair"}, fallback: 3, want: 0, wantErr: `[state-machine.harness-repair] max-failed-attempts -1 of .shampoo/settings.toml is negative`},
		{name: "when ParseBudget with max-failed-attempts in another table then returns the fallback", settings: "[state-machine.review]\nmax-failed-attempts = 1\n", table: BudgetTable{name: "workflow-review"}, fallback: 3, want: 3, wantErr: `<nil>`},
		{name: "when ParseBudget with no settings and another fallback then returns it", settings: "", table: BudgetTable{name: "review"}, fallback: 2, want: 2, wantErr: `<nil>`},
		{name: "when ParseBudget with a state-machine that is an integer then returns an error naming the table", settings: "state-machine = 3\n", table: BudgetTable{name: "workflow-review"}, fallback: 3, want: 0, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table`},
		{name: "when ParseBudget with a negative max-failed-attempts of the table then returns an error naming the table", settings: "state-machine.review.max-failed-attempts = -1\n", table: BudgetTable{name: "review"}, fallback: 2, want: 0, wantErr: `[state-machine.review] max-failed-attempts -1 of .shampoo/settings.toml is negative`},
		{name: "when ParseBudget with a max-failed-attempts of the table that is a string then returns an error naming the table", settings: "state-machine.workflow-review.max-failed-attempts = \"3\"\n", table: BudgetTable{name: "workflow-review"}, fallback: 3, want: 0, wantErr: `[state-machine.workflow-review] max-failed-attempts of .shampoo/settings.toml is not an integer`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			got, err := ParseBudget(settings, tt.table, tt.fallback)

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseCharge(t *testing.T) {
	tests := []struct {
		name     string
		failures Count
		budget   Budget
		want     Charge
		wantErr  error
	}{
		{name: "when ParseCharge with fewer failed runs than the budget then returns the next failed run charged", failures: Counted{Entries: 2}, budget: 3, want: Charged{Failure: 2}},
		{name: "when ParseCharge with as many failed runs as the budget then returns Spent", failures: Counted{Entries: 3}, budget: 3, want: Spent{}},
		{name: "when ParseCharge with no budget then returns Spent", failures: Counted{}, budget: 0, want: Spent{}},
		{name: "when ParseCharge with failed runs that cannot be counted then returns the error", failures: Uncountable{Err: errors.New("permission denied")}, budget: 3, wantErr: errors.New("cannot count the failed runs in the ledger: permission denied")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCharge(tt.failures, tt.budget)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseChargeProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseCharge with failed runs below the budget then returns the next one charged", property: func(failed uint16, more uint16) bool {
			got, err := ParseCharge(Counted{Entries: int(failed)}, Budget(int(failed)+int(more)+1))
			return err == nil && got == Charged{Failure: FailedRun(failed)}
		}},
		{name: "when ParseCharge with failed runs reaching the budget then returns Spent", property: func(budget uint16, over uint16) bool {
			got, err := ParseCharge(Counted{Entries: int(budget) + int(over)}, Budget(budget))
			return err == nil && got == Spent{}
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
