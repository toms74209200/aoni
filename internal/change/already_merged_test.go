//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseAlreadyMerged(t *testing.T) {
	tests := []struct {
		name      string
		branch    string
		created   int64
		remote    string
		remoteErr error
		url       string
		list      string
		listErr   error
		want      func(PR) Decision
		wantErr   string
	}{
		{name: "when ParseAlreadyMerged with no pull request then returns the PR it was given untold", branch: "add-greeting", created: 1700000000, list: `[]`, want: func(pr PR) Decision { return Untold{PR: pr} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with an open pull request then returns the PR it was given untold", branch: "add-greeting", created: 1700000000, list: `[{"state":"OPEN","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Untold{PR: pr} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a closed pull request then returns the PR it was given untold", branch: "add-greeting", created: 1700000000, list: `[{"state":"CLOSED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Untold{PR: pr} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a merged pull request created with the branch then returns Merged by the approver", branch: "add-greeting", created: 1700000000, list: `[{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Settled{State: Merged{By: pr.Approval.By}} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a merged pull request created a second before the branch then returns the PR it was given untold", branch: "add-greeting", created: 1700000000, list: `[{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:19Z"}]`, want: func(pr PR) Decision { return Untold{PR: pr} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with an open pull request before a merged one then returns Merged by the approver", branch: "add-greeting", created: 1700000000, list: `[{"state":"OPEN","isCrossRepository":false,"createdAt":"2023-11-14T22:13:21Z"},{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Settled{State: Merged{By: pr.Approval.By}} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a merged pull request from a fork while the branch is unpushed then returns the PR it was given untold", branch: "add-greeting", created: 1700000000, list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Untold{PR: pr} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a merged pull request from the fork the branch is pushed to then returns Merged by the approver", branch: "add-greeting", created: 1700000000, remote: "fork\n", url: "https://github.com/agent/aoni.git\n", list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Settled{State: Merged{By: pr.Approval.By}} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a merged pull request from upstream while the branch is pushed to a fork then returns the PR it was given untold", branch: "add-greeting", created: 1700000000, remote: "fork\n", url: "https://github.com/agent/aoni.git\n", list: `[{"state":"MERGED","isCrossRepository":false,"headRepositoryOwner":{"login":"owner"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Untold{PR: pr} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a merged pull request from the fork the branch is pushed to named in another case then returns Merged by the approver", branch: "add-greeting", created: 1700000000, remote: "fork\n", url: "https://github.com/Agent/Aoni.git\n", list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Settled{State: Merged{By: pr.Approval.By}} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a merged pull request from another name of the owner the branch is pushed to then returns the PR it was given untold", branch: "add-greeting", created: 1700000000, remote: "fork\n", url: "https://github.com/agent/other.git\n", list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Untold{PR: pr} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a merged pull request from a deleted fork while the branch is pushed to a fork then returns the PR it was given untold", branch: "add-greeting", created: 1700000000, remote: "fork\n", url: "https://github.com/agent/aoni.git\n", list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":null,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(pr PR) Decision { return Untold{PR: pr} }, wantErr: `<nil>`},
		{name: "when ParseAlreadyMerged with a pull request of a state gh does not give then returns an error", branch: "add-greeting", created: 1700000000, list: `[{"state":"DRAFT","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(PR) Decision { return nil }, wantErr: `gh gave no pull request: "DRAFT" is not the state of a pull request`},
		{name: "when ParseAlreadyMerged with output that is no JSON then returns an error", branch: "add-greeting", created: 1700000000, list: `HTTP 502`, want: func(PR) Decision { return nil }, wantErr: `gh gave no list of pull requests: invalid character 'H' looking for beginning of value`},
		{name: "when ParseAlreadyMerged with pull requests that cannot be read then returns an error naming the branch", branch: "add-greeting", created: 1700000000, listErr: errors.New("exit status 1"), want: func(PR) Decision { return nil }, wantErr: `cannot read the pull request of the branch "add-greeting" from gh: exit status 1`},
		{name: "when ParseAlreadyMerged with a push remote that cannot be read then returns an error naming the branch", branch: "add-greeting", created: 1700000000, remoteErr: errors.New("exit status 128"), want: func(PR) Decision { return nil }, wantErr: `cannot read from git the repository the branch "add-greeting" is pushed to: exit status 128`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(tree Tree, created Known) bool {
				pr := PR{Approval: Approval{Tree: tree, By: ApprovedByHuman{}}, Action: OpenPR{}}
				created.At = tt.created

				got, err := ParseAlreadyMerged(tt.branch, created, pr, func() ([]byte, error) {
					return []byte(tt.remote), tt.remoteErr
				}, func(string) ([]byte, error) {
					return []byte(tt.url), nil
				}, func() ([]byte, error) {
					return []byte(tt.list), tt.listErr
				})

				return reflect.DeepEqual(got, tt.want(pr)) && fmt.Sprint(err) == tt.wantErr
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
