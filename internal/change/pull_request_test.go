//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParsePullRequest(t *testing.T) {
	tests := []struct {
		name    string
		state   string
		want    func([]CommitID) PullRequest
		wantErr string
	}{
		{name: "when ParsePullRequest with an open state then returns an open pull request of the commits", state: "OPEN", want: func(commits []CommitID) PullRequest { return OpenPullRequest{Commits: commits} }, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a closed state then returns a closed pull request of the commits", state: "CLOSED", want: func(commits []CommitID) PullRequest { return ClosedPullRequest{Commits: commits} }, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a merged state then returns a merged pull request", state: "MERGED", want: func([]CommitID) PullRequest { return MergedPullRequest{} }, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a state in lowercase then returns an error", state: "open", want: func([]CommitID) PullRequest { return nil }, wantErr: `"open" is not the state of a pull request`},
		{name: "when ParsePullRequest with no state then returns an error", state: "", want: func([]CommitID) PullRequest { return nil }, wantErr: `"" is not the state of a pull request`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(commits []CommitID) bool {
				got, err := ParsePullRequest(tt.state, commits)

				return reflect.DeepEqual(got, tt.want(commits)) && fmt.Sprint(err) == tt.wantErr
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
