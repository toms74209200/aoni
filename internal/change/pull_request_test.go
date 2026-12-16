//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
	"time"
)

func TestParsePullRequest(t *testing.T) {
	tests := []struct {
		name         string
		state        string
		mergeability Mergeability
		want         func(PullRequestNumber, []CommitID, time.Time, Changed) PullRequest
		wantErr      string
	}{
		{name: "when ParsePullRequest with an open state then returns an open pull request of the commits", state: "OPEN", mergeability: Mergeable{}, want: func(pullRequest PullRequestNumber, commits []CommitID, latest time.Time, changed Changed) PullRequest {
			return OpenPullRequest{Number: pullRequest, Commits: commits, Latest: latest, Changed: changed, Mergeability: Mergeable{}}
		}, wantErr: `<nil>`},
		{name: "when ParsePullRequest with an open state that conflicts then returns an open pull request that conflicts", state: "OPEN", mergeability: Conflicting{}, want: func(pullRequest PullRequestNumber, commits []CommitID, latest time.Time, changed Changed) PullRequest {
			return OpenPullRequest{Number: pullRequest, Commits: commits, Latest: latest, Changed: changed, Mergeability: Conflicting{}}
		}, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a closed state then returns a closed pull request of the commits", state: "CLOSED", mergeability: MergeUnknown{}, want: func(_ PullRequestNumber, commits []CommitID, latest time.Time, changed Changed) PullRequest {
			return ClosedPullRequest{Commits: commits, Latest: latest, Changed: changed}
		}, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a merged state then returns a merged pull request", state: "MERGED", mergeability: MergeUnknown{}, want: func(PullRequestNumber, []CommitID, time.Time, Changed) PullRequest { return MergedPullRequest{} }, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a state in lowercase then returns an error", state: "open", mergeability: Mergeable{}, want: func(PullRequestNumber, []CommitID, time.Time, Changed) PullRequest { return nil }, wantErr: `"open" is not the state of a pull request`},
		{name: "when ParsePullRequest with no state then returns an error", state: "", mergeability: Mergeable{}, want: func(PullRequestNumber, []CommitID, time.Time, Changed) PullRequest { return nil }, wantErr: `"" is not the state of a pull request`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(pullRequest PullRequestNumber, commits []CommitID, committed int64, changed Changed) bool {
				latest := time.UnixMilli(committed)

				got, err := ParsePullRequest(tt.state, pullRequest, commits, latest, changed, tt.mergeability)

				return reflect.DeepEqual(got, tt.want(pullRequest, commits, latest, changed)) && fmt.Sprint(err) == tt.wantErr
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
