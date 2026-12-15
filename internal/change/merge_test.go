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
		list    string
		want    func(PR) State
		wantErr string
	}{
		{name: "when ParseMerge with no pull request then returns the PR as given", list: `[]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with an open pull request then returns the PR as given", list: `[{"state":"OPEN"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a closed pull request then returns the PR as given", list: `[{"state":"CLOSED"}]`, want: func(approved PR) State { return approved }, wantErr: `<nil>`},
		{name: "when ParseMerge with a merged pull request then returns Merged", list: `[{"state":"MERGED"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with a closed pull request before a merged one then returns Merged", list: `[{"state":"CLOSED"},{"state":"MERGED"}]`, want: func(PR) State { return Merged{} }, wantErr: `<nil>`},
		{name: "when ParseMerge with output that is no JSON then returns an error", list: `HTTP 502`, want: func(PR) State { return nil }, wantErr: `gh gave no list of pull requests: invalid character 'H' looking for beginning of value`},
		{name: "when ParseMerge with a JSON object instead of a list then returns an error", list: `{"state":"MERGED"}`, want: func(PR) State { return nil }, wantErr: `gh gave no list of pull requests: json: cannot unmarshal object into Go value of type []struct { State string "json:\"state\"" }`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(approved PR) bool {
				got, err := ParseMerge(approved, []byte(tt.list))

				return reflect.DeepEqual(got, tt.want(approved)) && fmt.Sprint(err) == tt.wantErr
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
