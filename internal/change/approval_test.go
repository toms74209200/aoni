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
		{name: "when ParseApproval with a SHA-1 tree given then returns it", property: func(id [20]byte) bool {
			want := Approval{Tree: Tree(hex.EncodeToString(id[:]))}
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
			return fmt.Sprint(err) == fmt.Sprintf("the approval holds the unknown key %q", key)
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
		{name: "when ParseApproval with a tree given then returns it", input: `{"tree": "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, want: Approval{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, wantErr: `<nil>`},
		{name: "when ParseApproval with a tree that is not an object id then returns an error", input: `{"tree": "t"}`, wantErr: `the "tree" of the approval: "t" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseApproval with input that is not JSON then returns an error", input: `tree: t`, wantErr: `the approval is not one JSON object: `},
		{name: "when ParseApproval with an empty JSON object then returns an error naming the tree", input: `{}`, wantErr: `the approval lacks "tree"`},
		{name: "when ParseApproval with an empty tree then returns an error", input: `{"tree": ""}`, wantErr: `the "tree" of the approval is empty or null`},
		{name: "when ParseApproval with a number for the tree then returns an error", input: `{"tree": 1}`, wantErr: `the "tree" of the approval is of the wrong type: `},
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
