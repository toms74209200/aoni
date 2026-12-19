//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestParseHandOver(t *testing.T) {
	tests := []struct {
		name       string
		lines      []Tally
		reviews    []int
		directions []int
		settings   string
		unread     error
		want       []string
		wantErr    string
	}{
		{name: "when ParseHandOver with no workflow review then returns the budget left reading no settings", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{}, directions: []int{}, settings: "[state-machine.workflow-review\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review that did not improve its measure and no budget then returns it handed over", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: []string{"10"}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review that made its measure worse and no budget then returns it handed over", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: []string{"10"}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a failed workflow review and no settings then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with as many failed workflow reviews as the budget then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "state-machine.workflow-review.max-failed-attempts = 1\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with more failed workflow reviews in a row than the budget then returns them in order", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1000, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11, 22}, directions: []int{}, settings: "state-machine = { workflow-review = { max-failed-attempts = 1 } }\n", want: []string{"10", "21"}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review that improved its measure then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with an improved workflow review after a failed one then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1000, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11, 22}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review followed by 9 changes then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review followed by another before 10 changes then returns only the later", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11, 17}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: []string{"16"}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review of no effect for fewer than 10 changes before it then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{6}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review before any change then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{0}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a direction after a failed workflow review then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1}, reviews: []int{11}, directions: []int{21}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a direction between a workflow review and its changes then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{15}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a failed workflow review after a direction then returns only it", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1000, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11, 22}, directions: []int{21}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: []string{"21"}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a failed workflow review and settings that are not TOML then returns an error", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table`},
		{name: "when ParseHandOver with a failed workflow review and a workflow-review that is an integer then returns an error", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "state-machine.workflow-review = 3\n", want: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table`},
		{name: "when ParseHandOver with a failed workflow review and a max-failed-attempts that is a string then returns an error", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "state-machine.workflow-review.max-failed-attempts = \"3\"\n", want: nil, wantErr: `[state-machine.workflow-review] max-failed-attempts of .shampoo/settings.toml is not an integer`},
		{name: "when ParseHandOver with a failed workflow review and a max-failed-attempts that is a float then returns an error", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "state-machine.workflow-review.max-failed-attempts = 1.5\n", want: nil, wantErr: `[state-machine.workflow-review] max-failed-attempts of .shampoo/settings.toml is not an integer`},
		{name: "when ParseHandOver with a failed workflow review and a negative max-failed-attempts then returns an error naming it", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "state-machine.workflow-review.max-failed-attempts = -1\n", want: nil, wantErr: `[state-machine.workflow-review] max-failed-attempts -1 of .shampoo/settings.toml is negative`},
		{name: "when ParseHandOver with a failed workflow review and settings that cannot be read then returns the error", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "", unread: errors.New("cannot read .shampoo/settings.toml: permission denied"), want: nil, wantErr: `cannot read .shampoo/settings.toml: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			history := []Statistic{}
			for i, lines := range tt.lines {
				for _, review := range tt.reviews {
					if review == i {
						history = append(history, WorkflowReview{})
					}
				}
				for _, direction := range tt.directions {
					if direction == i {
						history = append(history, HumanDirection{})
					}
				}
				history = append(history, MergedChange{Change: strconv.Itoa(i), Measures: Measures{ChangedLines: lines}})
			}

			keys := map[settingsKey]toml.Primitive{}
			meta, decodeErr := toml.Decode(tt.settings, &keys)
			var settings SettingsFile = settingsNotTOML{err: decodeErr}
			if decodeErr == nil {
				settings = settingsTables{meta: meta, keys: keys}
			}

			got, err := ParseHandOver(history, func() (SettingsFile, error) {
				return settings, tt.unread
			})

			var raised []string
			switch g := got.(type) {
			case HandedOver:
				for _, review := range g.Reviews {
					for _, outlier := range review.Outliers {
						raised = append(raised, outlier.Change)
					}
					if review.Effect == nil {
						t.Errorf("got the failed review %v with no effect", review)
					}
				}
			case BudgetLeft:
			}
			if !reflect.DeepEqual(raised, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
