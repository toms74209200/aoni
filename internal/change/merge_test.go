//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseMerge(t *testing.T) {
	tests := []struct {
		name     string
		approved PR
		list     string
		want     State
		wantErr  string
	}{
		{name: "when ParseMerge with no pull request then returns the PR as given", approved: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, list: `[]`, want: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, wantErr: `<nil>`},
		{name: "when ParseMerge with an open pull request then returns the PR as given", approved: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, list: `[{"state":"OPEN"}]`, want: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, wantErr: `<nil>`},
		{name: "when ParseMerge with a closed pull request then returns the PR as given", approved: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, list: `[{"state":"CLOSED"}]`, want: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request then returns Merged", approved: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, list: `[{"state":"MERGED"}]`, want: Merged{}, wantErr: `<nil>`},
		{name: "when ParseMerge with a closed pull request before a merged one then returns Merged", approved: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, list: `[{"state":"CLOSED"},{"state":"MERGED"}]`, want: Merged{}, wantErr: `<nil>`},
		{name: "when ParseMerge with output that is no JSON then returns an error", approved: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, list: `HTTP 502`, want: nil, wantErr: `gh gave no list of pull requests: invalid character 'H' looking for beginning of value`},
		{name: "when ParseMerge with a JSON object instead of a list then returns an error", approved: PR{Approval: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, list: `{"state":"MERGED"}`, want: nil, wantErr: `gh gave no list of pull requests: json: cannot unmarshal object into Go value of type []struct { State string "json:\"state\"" }`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMerge(tt.approved, []byte(tt.list))

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
