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
		name    string
		state   string
		want    func(PullRequestNumber, []CommitID, time.Time, Changed, Mergeability, []string, string, time.Time) PullRequest
		wantErr string
	}{
		{name: "when ParsePullRequest with an open state then returns an open pull request of the commits and its mergeability", state: "OPEN", want: func(pullRequest PullRequestNumber, commits []CommitID, latest time.Time, changed Changed, mergeability Mergeability, requested []string, author string, opened time.Time) PullRequest {
			return OpenPullRequest{Number: pullRequest, Commits: commits, Latest: latest, Changed: changed, Mergeability: mergeability, Requested: requested, Author: author, Opened: opened}
		}, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a closed state then returns a closed pull request of the commits", state: "CLOSED", want: func(pullRequest PullRequestNumber, commits []CommitID, latest time.Time, changed Changed, _ Mergeability, requested []string, author string, opened time.Time) PullRequest {
			return ClosedPullRequest{Number: pullRequest, Commits: commits, Latest: latest, Changed: changed, Requested: requested, Author: author, Opened: opened}
		}, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a merged state then returns a merged pull request", state: "MERGED", want: func(PullRequestNumber, []CommitID, time.Time, Changed, Mergeability, []string, string, time.Time) PullRequest {
			return MergedPullRequest{}
		}, wantErr: `<nil>`},
		{name: "when ParsePullRequest with a state in lowercase then returns an error", state: "open", want: func(PullRequestNumber, []CommitID, time.Time, Changed, Mergeability, []string, string, time.Time) PullRequest {
			return nil
		}, wantErr: `"open" is not the state of a pull request`},
		{name: "when ParsePullRequest with no state then returns an error", state: "", want: func(PullRequestNumber, []CommitID, time.Time, Changed, Mergeability, []string, string, time.Time) PullRequest {
			return nil
		}, wantErr: `"" is not the state of a pull request`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mergeabilities := []Mergeability{Mergeable{}, Conflicting{}, MergeUnknown{}}
			property := func(pullRequest PullRequestNumber, commits []CommitID, committed int64, changed Changed, pick uint8, requested []string, author string, created int64) bool {
				latest := time.UnixMilli(committed)
				opened := time.UnixMilli(created)
				mergeability := mergeabilities[int(pick)%len(mergeabilities)]

				got, err := ParsePullRequest(tt.state, pullRequest, commits, latest, changed, mergeability, requested, author, opened)

				return reflect.DeepEqual(got, tt.want(pullRequest, commits, latest, changed, mergeability, requested, author, opened)) && fmt.Sprint(err) == tt.wantErr
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
