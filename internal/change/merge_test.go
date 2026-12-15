//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseMerge(t *testing.T) {
	tests := []struct {
		name    string
		created int64
		push    Push
		list    string
		want    func(PR) State
		wantErr string
	}{
		{name: "when ParseMerge with no pull request then returns the PR as given", created: 1700000000, push: Unpushed{}, list: `[]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with an open pull request then returns the PR as given", created: 1700000000, push: Unpushed{}, list: `[{"state":"OPEN","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a closed pull request then returns the PR as given", created: 1700000000, push: Unpushed{}, list: `[{"state":"CLOSED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request created with the branch then returns Merged", created: 1700000000, push: Unpushed{}, list: `[{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request created a second after the branch then returns Merged", created: 1700000000, push: Unpushed{}, list: `[{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:21Z"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request created a second before the branch then returns the PR as given", created: 1700000000, push: Unpushed{}, list: `[{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:19Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from a fork then returns the PR as given", created: 1700000000, push: Unpushed{}, list: `[{"state":"MERGED","isCrossRepository":true,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a closed pull request before a merged one then returns Merged", created: 1700000000, push: Unpushed{}, list: `[{"state":"CLOSED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"},{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from a fork before a merged one of the branch then returns Merged", created: 1700000000, push: Unpushed{}, list: `[{"state":"MERGED","isCrossRepository":true,"createdAt":"2023-11-14T22:13:20Z"},{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from the fork the branch is pushed to then returns Merged", created: 1700000000, push: PushedTo{Owner: "agent", Name: "aoni"}, list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from the fork the branch is pushed to named in another case then returns Merged", created: 1700000000, push: PushedTo{Owner: "Agent", Name: "AONI"}, list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from another owner of the name the branch is pushed to then returns the PR as given", created: 1700000000, push: PushedTo{Owner: "other", Name: "aoni"}, list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from another name of the owner the branch is pushed to then returns the PR as given", created: 1700000000, push: PushedTo{Owner: "agent", Name: "other"}, list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from upstream while the branch is pushed to a fork then returns the PR as given", created: 1700000000, push: PushedTo{Owner: "agent", Name: "aoni"}, list: `[{"state":"MERGED","isCrossRepository":false,"headRepositoryOwner":{"login":"owner"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from upstream while the branch is pushed to upstream then returns Merged", created: 1700000000, push: PushedTo{Owner: "owner", Name: "aoni"}, list: `[{"state":"MERGED","isCrossRepository":false,"headRepositoryOwner":{"login":"owner"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with an open pull request from the fork the branch is pushed to then returns the PR as given", created: 1700000000, push: PushedTo{Owner: "agent", Name: "aoni"}, list: `[{"state":"OPEN","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from the fork the branch is pushed to created before the branch then returns the PR as given", created: 1700000000, push: PushedTo{Owner: "agent", Name: "aoni"}, list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"agent"},"headRepository":{"name":"aoni"},"createdAt":"2023-11-14T22:13:19Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from a deleted fork while the branch is pushed to a fork then returns the PR as given", created: 1700000000, push: PushedTo{Owner: "", Name: "aoni"}, list: `[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":""},"headRepository":null,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request from a deleted repository not a fork while the branch is unpushed then returns Merged", created: 1700000000, push: Unpushed{}, list: `[{"state":"MERGED","isCrossRepository":false,"headRepositoryOwner":{"login":""},"headRepository":null,"createdAt":"2023-11-14T22:13:20Z"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with output that is no JSON then returns an error", created: 1700000000, push: Unpushed{}, list: `HTTP 502`, want: func(PR) State { return nil }, wantErr: `gh gave no list of pull requests: invalid character 'H' looking for beginning of value`},
		{name: "when ParseMerge with a JSON object instead of a list then returns an error", created: 1700000000, push: Unpushed{}, list: `{"state":"MERGED","isCrossRepository":false,"createdAt":"2023-11-14T22:13:20Z"}`, want: func(PR) State { return nil }, wantErr: `gh gave no list of pull requests: json: cannot unmarshal object into Go value of type []struct { State string "json:\"state\""; IsCrossRepository bool "json:\"isCrossRepository\""; HeadRepositoryOwner struct { Login string "json:\"login\"" } "json:\"headRepositoryOwner\""; HeadRepository *struct { Name string "json:\"name\"" } "json:\"headRepository\""; CreatedAt time.Time "json:\"createdAt\"" }`},
		{name: "when ParseMerge with a creation time that is no time then returns an error", created: 1700000000, push: Unpushed{}, list: `[{"state":"MERGED","isCrossRepository":false,"createdAt":"yesterday"}]`, want: func(PR) State { return nil }, wantErr: `gh gave no list of pull requests: parsing time "yesterday" as "2006-01-02T15:04:05Z07:00": cannot parse "yesterday" as "2006"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(approved PR, created Known) bool {
				created.At = tt.created
				got, err := ParseMerge(approved, created, tt.push, []byte(tt.list))

				return reflect.DeepEqual(got, tt.want(approved)) && fmt.Sprint(err) == tt.wantErr
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
