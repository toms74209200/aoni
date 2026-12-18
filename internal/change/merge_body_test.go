//go:build small

package change

import (
	"reflect"
	"testing"
	"testing/quick"
)

func TestMergeBodyOf(t *testing.T) {
	tests := []struct {
		name   string
		method MergeMethod
		by     Approver
		want   MergeBody
	}{
		{name: "when MergeBodyOf with MergeCommit and an approval by one rule then returns the trailer naming it", method: MergeCommit{}, by: ApprovedByRule{Rules: []string{"dependency-updates"}}, want: Trailer{Text: "Aoni-Human-Review: skipped (dependency-updates)"}},
		{name: "when MergeBodyOf with SquashMerge and an approval by two rules then returns the trailer naming them in their order", method: SquashMerge{}, by: ApprovedByRule{Rules: []string{"lock-files", "dependency-updates"}}, want: Trailer{Text: "Aoni-Human-Review: skipped (lock-files, dependency-updates)"}},
		{name: "when MergeBodyOf with MergeCommit and an approval by rule recorded without rules then returns the trailer naming no rule", method: MergeCommit{}, by: ApprovedByRule{}, want: Trailer{Text: "Aoni-Human-Review: skipped"}},
		{name: "when MergeBodyOf with SquashMerge and an approval by rule recorded without rules then returns the trailer naming no rule", method: SquashMerge{}, by: ApprovedByRule{}, want: Trailer{Text: "Aoni-Human-Review: skipped"}},
		{name: "when MergeBodyOf with RebaseMerge and an approval by rule then returns no trailer", method: RebaseMerge{}, by: ApprovedByRule{Rules: []string{"dependency-updates"}}, want: NoTrailer{}},
		{name: "when MergeBodyOf with MergeCommit and an approval by the human then returns no trailer", method: MergeCommit{}, by: ApprovedByHuman{}, want: NoTrailer{}},
		{name: "when MergeBodyOf with SquashMerge and an approval by the human then returns no trailer", method: SquashMerge{}, by: ApprovedByHuman{}, want: NoTrailer{}},
		{name: "when MergeBodyOf with SquashMerge and an approval without by then returns no trailer", method: SquashMerge{}, by: ApprovedByUnknown{}, want: NoTrailer{}},
		{name: "when MergeBodyOf with MergeCommit and an approval without by then returns no trailer", method: MergeCommit{}, by: ApprovedByUnknown{}, want: NoTrailer{}},
		{name: "when MergeBodyOf with RebaseMerge and an approval by rule recorded without rules then returns no trailer", method: RebaseMerge{}, by: ApprovedByRule{}, want: NoTrailer{}},
		{name: "when MergeBodyOf with RebaseMerge and an approval by the human then returns no trailer", method: RebaseMerge{}, by: ApprovedByHuman{}, want: NoTrailer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(tree Tree) bool {
				got := MergeBodyOf(tt.method, Approval{Tree: tree, By: tt.by})

				return reflect.DeepEqual(got, tt.want)
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestMergeBodyArguments(t *testing.T) {
	tests := []struct {
		name string
		body MergeBody
		want []string
	}{
		{name: "when Arguments with a Trailer then returns --body with its text", body: Trailer{Text: "Aoni-Human-Review: skipped (dependency-updates)"}, want: []string{"--body", "Aoni-Human-Review: skipped (dependency-updates)"}},
		{name: "when Arguments with NoTrailer then returns no argument", body: NoTrailer{}, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.body.Arguments()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
