//go:build small

package change

import (
	"fmt"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestParseInUse(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     []string
		wantErr  string
	}{
		{name: "when ParseInUse with no settings then returns all four severities", settings: "", want: []string{"must", "task", "imo", "nit"}, wantErr: `<nil>`},
		{name: "when ParseInUse with a review table without the key then returns all four severities", settings: "[state-machine.review]\nmax-reviews = 3\n", want: []string{"must", "task", "imo", "nit"}, wantErr: `<nil>`},
		{name: "when ParseInUse with nit and must then returns must and nit in this order", settings: "[state-machine.review]\nseverities = [\"nit\", \"must\"]\n", want: []string{"must", "nit"}, wantErr: `<nil>`},
		{name: "when ParseInUse with must alone inline then returns must", settings: "state-machine = { review = { severities = [\"must\"] } }\n", want: []string{"must"}, wantErr: `<nil>`},
		{name: "when ParseInUse with imo, must and task then returns must, task and imo in this order", settings: "state-machine.review.severities = [\"imo\", \"must\", \"task\"]\n", want: []string{"must", "task", "imo"}, wantErr: `<nil>`},
		{name: "when ParseInUse with no must then returns an error", settings: "state-machine.review.severities = [\"task\", \"nit\"]\n", wantErr: `[state-machine.review] severities of .shampoo/settings.toml does not hold must`},
		{name: "when ParseInUse with an empty array then returns an error", settings: "state-machine.review.severities = []\n", wantErr: `[state-machine.review] severities of .shampoo/settings.toml does not hold must`},
		{name: "when ParseInUse with must twice then returns an error", settings: "state-machine.review.severities = [\"must\", \"must\"]\n", wantErr: `[state-machine.review] severities of .shampoo/settings.toml holds must more than once`},
		{name: "when ParseInUse with an unknown name then returns an error", settings: "state-machine.review.severities = [\"must\", \"should\"]\n", wantErr: `[state-machine.review] severities of .shampoo/settings.toml holds should, none of [must task imo nit]`},
		{name: "when ParseInUse with an item that is no string then returns an error", settings: "state-machine.review.severities = [\"must\", 1]\n", wantErr: `[state-machine.review] severities of .shampoo/settings.toml holds 1, none of [must task imo nit]`},
		{name: "when ParseInUse with a string then returns an error", settings: "state-machine.review.severities = \"must\"\n", wantErr: `[state-machine.review] severities of .shampoo/settings.toml is not an array`},
		{name: "when ParseInUse with a review that is a string then returns an error", settings: "state-machine.review = \"must\"\n", wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review] a table: `},
		{name: "when ParseInUse with settings that are not TOML then returns an error", settings: "[state-machine.review\n", wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review] a table: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}
			inUse, err := ParseInUse(settings)

			var got []string
			for _, s := range inUse.severities {
				got = append(got, s.Severity)
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestInUseJudge(t *testing.T) {
	tests := []struct {
		name    string
		inUse   InUse
		graded  Graded
		wantErr string
	}{
		{name: "when Judge with severities all in use then returns no error", inUse: InUse{severities: []Severity{{Severity: "must"}, {Severity: "nit"}}}, graded: Graded{severities: []said{{path: "findings[0].severity", word: "must"}, {path: "findings[1].severity", word: "nit"}}}, wantErr: `<nil>`},
		{name: "when Judge with a severity not in use then returns an error naming its path and the severity", inUse: InUse{severities: []Severity{{Severity: "must"}, {Severity: "imo"}}}, graded: Graded{severities: []said{{order: order{finding: 0}, path: "findings[0].severity", word: "must"}, {order: order{finding: 1}, path: "findings[1].severity", word: "nit"}}}, wantErr: `findings[1].severity "nit" is not in use; give one of the severities in use ["must" "imo"] of [state-machine.review] of .shampoo/settings.toml`},
		{name: "when Judge with two severities not in use then returns an error naming each on a line of its own", inUse: InUse{severities: []Severity{{Severity: "must"}}}, graded: Graded{severities: []said{{order: order{finding: 0}, path: "findings[0].severity", word: "task"}, {order: order{finding: 1}, path: "findings[1].severity", word: "imo"}}}, wantErr: "findings[0].severity \"task\" is not in use; give one of the severities in use [\"must\"] of [state-machine.review] of .shampoo/settings.toml\nfindings[1].severity \"imo\" is not in use; give one of the severities in use [\"must\"] of [state-machine.review] of .shampoo/settings.toml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.inUse.Judge(tt.graded).Err()

			if fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
