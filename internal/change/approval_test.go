//go:build small

package change

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseApprovalProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseApproval with a SHA-1 tree given alone then returns it approved by a human", property: func(id [20]byte) bool {
			want := Approval{Tree: Tree(hex.EncodeToString(id[:])), By: ApprovedByHuman{}}
			input, err := json.Marshal(map[string]string{"tree": string(want.Tree)})
			if err != nil {
				return false
			}
			got, err := ParseApproval(input)
			return err == nil && got == want
		}},
		{name: "when ParseApproval with a key besides the tree then returns an error naming it", property: func(first rune, rest string) bool {
			key := "x" + string(first) + rest
			input, err := json.Marshal(map[string]string{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", key: "v"})
			if err != nil {
				return false
			}
			_, err = ParseApproval(input)
			return fmt.Sprint(err) == fmt.Sprintf("%s is not a field of an approval", key)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseApproval(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Approval
		wantErr string
	}{
		{name: "when ParseApproval with a tree given alone then returns it approved by a human", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByHuman{}}, wantErr: `<nil>`},
		{name: "when ParseApproval with a tree approved by a human then returns it approved by a human", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "human"}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByHuman{}}, wantErr: `<nil>`},
		{name: "when ParseApproval with a tree approved by a rule then returns it approved by a rule", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "rule"}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", By: ApprovedByRule{}}, wantErr: `<nil>`},
		{name: "when ParseApproval with an approver neither a human nor a rule then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": "bot"}`, wantErr: `by "bot" is neither "human" nor "rule"`},
		{name: "when ParseApproval with a number for the approver then returns an error", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "by": 1}`, wantErr: `by is of the wrong type: `},
		{name: "when ParseApproval with a tree that is not an object id then returns an error", input: `{"tree": "t"}`, wantErr: `tree: "t" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseApproval with input that is not JSON then returns an error", input: `tree: t`, wantErr: `the approval is not one JSON object: `},
		{name: "when ParseApproval with an empty JSON object then returns an error naming the tree", input: `{}`, wantErr: `the approval lacks "tree"`},
		{name: "when ParseApproval with an empty tree then returns an error", input: `{"tree": ""}`, wantErr: `tree is empty or null`},
		{name: "when ParseApproval with a number for the tree then returns an error", input: `{"tree": 1}`, wantErr: `tree is of the wrong type: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseApproval([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
