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
		wantEffect []map[string]Trend
		wantErr    string
	}{
		{name: "when ParseHandOver with no workflow review then returns the budget left reading no settings", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{}, directions: []int{}, settings: "[state-machine.workflow-review\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review that did not improve its measure and no budget then returns it handed over", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: []string{"10"}, wantEffect: []map[string]Trend{{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Unchanged{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review that made its measure worse and no budget then returns it handed over", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: []string{"10"}, wantEffect: []map[string]Trend{{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Worse{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a failed workflow review and no settings then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with as many failed workflow reviews as the budget then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "state-machine.workflow-review.max-failed-attempts = 1\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with more failed workflow reviews in a row than the budget then returns them in order", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1000, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11, 22}, directions: []int{}, settings: "state-machine = { workflow-review = { max-failed-attempts = 1 } }\n", want: []string{"10", "21"}, wantEffect: []map[string]Trend{{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Unchanged{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}, {"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Unchanged{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review that improved its measure then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with an improved workflow review after a failed one then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1000, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reviews: []int{11, 22}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review followed by 9 changes then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review followed by another before 10 changes then returns only the later", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11, 17}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: []string{"16"}, wantEffect: []map[string]Trend{{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Unchanged{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review of no effect for fewer than 10 changes before it then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{6}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a workflow review before any change then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{0}, directions: []int{}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a direction after a failed workflow review then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1}, reviews: []int{11}, directions: []int{21}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a direction between a workflow review and its changes then returns the budget left", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{15}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: nil, wantEffect: nil, wantErr: `<nil>`},
		{name: "when ParseHandOver with a failed workflow review after a direction then returns only it", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1000, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11, 22}, directions: []int{21}, settings: "[state-machine.workflow-review]\nmax-failed-attempts = 0\n", want: []string{"21"}, wantEffect: []map[string]Trend{{"rounds": Unchanged{}, "must-findings": Unchanged{}, "failed-runs": Unchanged{}, "stuck": Unchanged{}, "questions": Unchanged{}, "changed-lines": Unchanged{}, "lead-time": Unchanged{}, "must-threads": Unchanged{}, "shift-right-threads": Unchanged{}}}, wantErr: `<nil>`},
		{name: "when ParseHandOver with a failed workflow review and settings that are not TOML then returns an error", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "[state-machine.workflow-review\n", want: nil, wantEffect: nil, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.workflow-review] a table`},
		{name: "when ParseHandOver with a failed workflow review and settings that cannot be read then returns the error", lines: []Tally{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, reviews: []int{11}, directions: []int{}, settings: "", unread: errors.New("cannot read .shampoo/settings.toml: permission denied"), want: nil, wantEffect: nil, wantErr: `cannot read .shampoo/settings.toml: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			history := []Statistic{}
			for i, lines := range tt.lines {
				for _, review := range tt.reviews {
					if review == i {
						history = append(history, WorkflowReview{Of: UnnamedChange{}})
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
			var judged []map[string]Trend
			switch g := got.(type) {
			case HandedOver:
				for _, review := range g.Reviews {
					for _, outlier := range review.Outliers {
						raised = append(raised, outlier.Change)
					}
					effect := map[string]Trend{}
					for _, compared := range review.Effect {
						effect[compared.Measure] = compared.Verdict
					}
					judged = append(judged, effect)
				}
			case BudgetLeft:
			}
			if !reflect.DeepEqual(raised, tt.want) || !reflect.DeepEqual(judged, tt.wantEffect) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v, %v", got, err, tt.want, tt.wantEffect, tt.wantErr)
			}
		})
	}
}
