//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParsePolicyReading(t *testing.T) {
	tests := []struct {
		name    string
		root    string
		rootErr error
		read    map[string][]PolicyFile
		readErr error
		want    reflect.Type
		told    string
	}{
		{name: "when ParsePolicyReading with the policies of the repository then returns them read", root: "/repo", read: map[string][]PolicyFile{"/repo": {{Name: "tests", Content: []byte("review = true\ntext = 't'\n")}}}, want: reflect.TypeFor[PoliciesRead](), told: "{[{tests t  true}]}"},
		{name: "when ParsePolicyReading with no root of the repository then returns why they are unread", rootErr: errors.New("exit status 128"), want: reflect.TypeFor[PoliciesUnread](), told: "{cannot find the root of the repository: exit status 128}"},
		{name: "when ParsePolicyReading with policies that cannot be read then returns why they are unread", root: "/repo", readErr: errors.New("permission denied"), want: reflect.TypeFor[PoliciesUnread](), told: "{cannot read the policies: permission denied}"},
		{name: "when ParsePolicyReading with a policy with no text then returns the file they are unread for", root: "/repo", read: map[string][]PolicyFile{"/repo": {{Name: "tests"}}}, want: reflect.TypeFor[PoliciesUnread](), told: "{.shampoo/policies/tests.toml has no text: a policy needs a text that is not empty}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParsePolicyReading(func() (string, error) {
				return tt.root, tt.rootErr
			}, func(root string) ([]PolicyFile, error) {
				return tt.read[root], tt.readErr
			})

			if reflect.TypeOf(got) != tt.want || fmt.Sprint(got) != tt.told {
				t.Errorf("got %T%v, want %v%s", got, got, tt.want, tt.told)
			}
		})
	}
}
