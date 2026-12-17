//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseStop(t *testing.T) {
	tests := []struct {
		name    string
		stop    LedgerRead
		want    Cause
		wantErr string
	}{
		{name: "when ParseStop with an empty stop then returns the failed runs as its cause", stop: Present{Content: []byte{}}, want: FailedRuns{}, wantErr: `<nil>`},
		{name: "when ParseStop with the policies of the reviews then returns them diverged", stop: Present{Content: []byte(`{"policies":["functions","dead-code"]}`)}, want: Diverged{Policies: []string{"functions", "dead-code"}}, wantErr: `<nil>`},
		{name: "when ParseStop with the checks of a time budget then returns them over budget", stop: Present{Content: []byte(`{"checks":["lint","test"]}` + "\n")}, want: OverBudget{Checks: []string{"lint", "test"}}, wantErr: `<nil>`},
		{name: "when ParseStop with the rules over their limits then returns them over budget", stop: Present{Content: []byte(`{"rules":["no-todo"]}` + "\n")}, want: OverBudget{Rules: []string{"no-todo"}}, wantErr: `<nil>`},
		{name: "when ParseStop with both checks and rules then returns them over budget", stop: Present{Content: []byte(`{"checks":["lint"],"rules":["no-todo","linter"]}`)}, want: OverBudget{Checks: []string{"lint"}, Rules: []string{"no-todo", "linter"}}, wantErr: `<nil>`},
		{name: "when ParseStop with no rule then returns an error", stop: Present{Content: []byte(`{"rules":[]}`)}, wantErr: `the ledger is broken: rules holds no rule`},
		{name: "when ParseStop with an empty rule then returns an error naming it", stop: Present{Content: []byte(`{"rules":[""]}`)}, wantErr: `the ledger is broken: rules[0] is empty or null`},
		{name: "when ParseStop with a key besides the checks then returns an error naming it", stop: Present{Content: []byte(`{"checks":["lint"],"review":1}`)}, wantErr: `the ledger is broken: review is not a field of the stop`},
		{name: "when ParseStop with checks that are not a list then returns an error", stop: Present{Content: []byte(`{"checks":"lint"}`)}, wantErr: `the ledger is broken: checks is not a JSON list: `},
		{name: "when ParseStop with no check then returns an error", stop: Present{Content: []byte(`{"checks":[]}`)}, wantErr: `the ledger is broken: checks holds no check`},
		{name: "when ParseStop with an empty check then returns an error naming it", stop: Present{Content: []byte(`{"checks":["lint",""]}`)}, wantErr: `the ledger is broken: checks[1] is empty or null`},
		{name: "when ParseStop with no stop then returns an error", stop: Absent{}, wantErr: `the ledger is broken: it counts the stop but holds none`},
		{name: "when ParseStop with a stop that cannot be read then returns the error", stop: Unreadable{Err: errors.New("permission denied")}, wantErr: `cannot read the stop in the ledger: permission denied`},
		{name: "when ParseStop with no read then returns an error", stop: nil, wantErr: `the stop in the ledger was not read: <nil>`},
		{name: "when ParseStop with a stop that is not JSON then returns an error", stop: Present{Content: []byte(`policies`)}, wantErr: `the ledger is broken: the stop is neither empty nor one JSON object: `},
		{name: "when ParseStop with JSON null then returns an error", stop: Present{Content: []byte(`null`)}, wantErr: `the ledger is broken: the stop is neither empty nor one JSON object: null`},
		{name: "when ParseStop with an object without policies then returns an error", stop: Present{Content: []byte(`{}`)}, wantErr: `the ledger is broken: the stop lacks "policies"`},
		{name: "when ParseStop with a key besides the policies then returns an error naming it", stop: Present{Content: []byte(`{"policies":["p"],"review":1}`)}, wantErr: `the ledger is broken: review is not a field of the stop`},
		{name: "when ParseStop with policies that are not a list then returns an error", stop: Present{Content: []byte(`{"policies":"p"}`)}, wantErr: `the ledger is broken: policies is not a JSON list: `},
		{name: "when ParseStop with no policy then returns an error", stop: Present{Content: []byte(`{"policies":[]}`)}, wantErr: `the ledger is broken: policies holds no policy`},
		{name: "when ParseStop with an empty policy then returns an error naming it", stop: Present{Content: []byte(`{"policies":["p",""]}`)}, wantErr: `the ledger is broken: policies[1] is empty or null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseStop(tt.stop)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestCauseString(t *testing.T) {
	tests := []struct {
		name  string
		cause Cause
		want  string
	}{
		{name: "when String with the failed runs then returns the budget of failed runs", cause: FailedRuns{}, want: "the failed runs of aoni guard task in this change ran over their budget"},
		{name: "when String with checks over time then returns the stop of their time budget", cause: OverBudget{Checks: []string{"lint", "test"}}, want: "the runs of the checks \"lint\", \"test\" in this change reached the stop of their time budget"},
		{name: "when String with rules over their limits then returns the stop of their budgets", cause: OverBudget{Rules: []string{"no-todo"}}, want: "the rules \"no-todo\" in this change reached the stop of their budget, of their workflow failures or of their exceptions"},
		{name: "when String with checks over time and rules over their limits then returns both", cause: OverBudget{Checks: []string{"lint"}, Rules: []string{"no-todo", "linter"}}, want: "the runs of the checks \"lint\" in this change reached the stop of their time budget, and the rules \"no-todo\", \"linter\" in this change reached the stop of their budget, of their workflow failures or of their exceptions"},
		{name: "when String with reviews diverged then returns the budget of reviews", cause: Diverged{Policies: []string{"p"}}, want: "the must findings of the reviews of this change did not converge within their budget"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.cause.String()

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
