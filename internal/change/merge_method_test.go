//go:build small

package change

import "testing"

func TestMergeMethodFlag(t *testing.T) {
	tests := []struct {
		name   string
		method MergeMethod
		want   string
	}{
		{name: "when Flag with MergeCommit then returns --merge", method: MergeCommit{}, want: "--merge"},
		{name: "when Flag with SquashMerge then returns --squash", method: SquashMerge{}, want: "--squash"},
		{name: "when Flag with RebaseMerge then returns --rebase", method: RebaseMerge{}, want: "--rebase"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.method.Flag()

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
