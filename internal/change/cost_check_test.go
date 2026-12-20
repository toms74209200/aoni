//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestParseCostCheck(t *testing.T) {
	tests := []struct {
		name      string
		settings  string
		checks    []Check
		checksErr error
		want      CostCheck
		wantErr   string
	}{
		{name: "when ParseCostCheck with no settings then returns uncosted", settings: "", checks: nil, checksErr: errors.New("unread"), want: Uncosted{}, wantErr: `<nil>`},
		{name: "when ParseCostCheck with a workflow-review table without the cost check then returns uncosted", settings: "[state-machine.workflow-review]\nmax-failed-attempts = 3\n", checks: nil, checksErr: errors.New("unread"), want: Uncosted{}, wantErr: `<nil>`},
		{name: "when ParseCostCheck with the cost check beside other keys then returns the check it names", settings: "[state-machine.review]\nseverities = [\"must\"]\n\n[state-machine.workflow-review]\nmax-failed-attempts = 3\ncost-check = \"costly\"\n", checks: []Check{{Name: "lint", Command: "scripts/lint.sh"}, {Name: "costly", Command: "scripts/costly.sh <records>"}}, checksErr: nil, want: CostedBy{Check: Check{Name: "costly", Command: "scripts/costly.sh <records>"}}, wantErr: `<nil>`},
		{name: "when ParseCostCheck with the cost check in an inline table then returns the check it names", settings: "state-machine = { workflow-review = { cost-check = \"costly\" } }\n", checks: []Check{{Name: "costly", Command: "exit 1"}}, checksErr: nil, want: CostedBy{Check: Check{Name: "costly", Command: "exit 1"}}, wantErr: `<nil>`},
		{name: "when ParseCostCheck with settings that are not TOML then returns an error", settings: "[state-machine.workflow-review\n", checks: nil, checksErr: nil, want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table`},
		{name: "when ParseCostCheck with a workflow-review that is not a table then returns an error", settings: "state-machine.workflow-review = 3\n", checks: nil, checksErr: nil, want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table`},
		{name: "when ParseCostCheck with a cost check that is not a string then returns an error", settings: "state-machine.workflow-review.cost-check = 1\n", checks: nil, checksErr: nil, want: nil, wantErr: `[state-machine.workflow-review] cost-check of .shampoo/settings.toml is not a string`},
		{name: "when ParseCostCheck with an empty cost check then returns an error", settings: "state-machine.workflow-review.cost-check = \"\"\n", checks: nil, checksErr: nil, want: nil, wantErr: `[state-machine.workflow-review] cost-check of .shampoo/settings.toml is empty`},
		{name: "when ParseCostCheck with a cost check naming no check then returns an error", settings: "state-machine.workflow-review.cost-check = \"missing\"\n", checks: []Check{{Name: "costly", Command: "exit 1"}}, checksErr: nil, want: nil, wantErr: `[state-machine.workflow-review] cost-check "missing" of .shampoo/settings.toml names no check of .shampoo/checks/`},
		{name: "when ParseCostCheck with checks that cannot be read then returns their error", settings: "state-machine.workflow-review.cost-check = \"costly\"\n", checks: nil, checksErr: errors.New("cannot read the configuration of the checks: permission denied"), want: nil, wantErr: `cannot read the configuration of the checks: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}

			got, err := ParseCostCheck(settings, func() ([]Check, error) { return tt.checks, tt.checksErr })

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
