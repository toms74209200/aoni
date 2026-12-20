//go:build small

package change

import "testing"

func TestActionMarshalText(t *testing.T) {
	tests := []struct {
		name   string
		action Action
		want   string
	}{
		{name: "when MarshalText with opening a pull request then returns open-pr", action: OpenPR{}, want: "open-pr"},
		{name: "when MarshalText with waiting then returns wait", action: Wait{}, want: "wait"},
		{name: "when MarshalText with merged then returns merged", action: MergedPR{}, want: "merged"},
		{name: "when MarshalText with reviewing the workflow then returns review-workflow", action: ReviewWorkflow{}, want: "review-workflow"},
		{name: "when MarshalText with handing to a human then returns hand-to-human", action: HandToHuman{}, want: "hand-to-human"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.action.MarshalText()

			if string(got) != tt.want || err != nil {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
