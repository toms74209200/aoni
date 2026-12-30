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
		read    []PolicyFile
		readErr error
		want    reflect.Type
		told    string
	}{
		{name: "when ParsePolicyReading with the policies of the repository then returns them read", read: []PolicyFile{{Name: "tests", Content: []byte("review = true\ntext = 't'\n")}}, want: reflect.TypeFor[PoliciesRead](), told: "{[{tests t  true}]}"},
		{name: "when ParsePolicyReading with policies that cannot be read then returns why they are unread", readErr: errors.New("permission denied"), want: reflect.TypeFor[PoliciesUnread](), told: "{cannot read the policies: permission denied}"},
		{name: "when ParsePolicyReading with a policy with no text then returns the file they are unread for", read: []PolicyFile{{Name: "tests"}}, want: reflect.TypeFor[PoliciesUnread](), told: "{.shampoo/policies/tests.toml has no text: a policy needs a text that is not empty}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParsePolicyReading(func() ([]PolicyFile, error) {
				return tt.read, tt.readErr
			})

			if reflect.TypeOf(got) != tt.want || fmt.Sprint(got) != tt.told {
				t.Errorf("got %T%v, want %v%s", got, got, tt.want, tt.told)
			}
		})
	}
}
