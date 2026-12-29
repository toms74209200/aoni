//go:build small

package change

import (
	"errors"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParsePolicyOutline(t *testing.T) {
	tests := []struct {
		name     string
		named    Breaking
		reading  PolicyReading
		want     PolicyOutline
		wantRead int
	}{
		{name: "when ParsePolicyOutline with no policy named then returns NoPolicy without reading the policies", named: NoPolicy{}, want: NoPolicy{}, wantRead: 0},
		{name: "when ParsePolicyOutline with a policy marked for review then returns its id", named: NamedPolicy{Name: "tests"}, reading: PoliciesRead{Policies: Policies{{ID: "layout"}, {ID: "tests", Review: true}}}, want: PolicyID("tests"), wantRead: 1},
		{name: "when ParsePolicyOutline with a policy not marked for review then returns its id", named: NamedPolicy{Name: "layout"}, reading: PoliciesRead{Policies: Policies{{ID: "layout"}, {ID: "tests", Review: true}}}, want: PolicyID("layout"), wantRead: 1},
		{name: "when ParsePolicyOutline with a name in another case than that of a policy then returns it as absent", named: NamedPolicy{Name: "Tests"}, reading: PoliciesRead{Policies: Policies{{ID: "tests"}}}, want: UntoldPolicy("absent"), wantRead: 1},
		{name: "when ParsePolicyOutline with a policy of a project without policies then returns it as absent", named: NamedPolicy{Name: "tests"}, reading: PoliciesRead{}, want: UntoldPolicy("absent"), wantRead: 1},
		{name: "when ParsePolicyOutline with policies that could not be read then returns the policy as unread", named: NamedPolicy{Name: "tests"}, reading: PoliciesUnread{Err: errors.New("permission denied")}, want: UntoldPolicy("unread"), wantRead: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var read int

			got := ParsePolicyOutline(tt.named, func() PolicyReading {
				read++
				return tt.reading
			})

			if got != tt.want || read != tt.wantRead {
				t.Errorf("got %#v after %d reads, want %#v after %d", got, read, tt.want, tt.wantRead)
			}
		})
	}
}

func TestParsePolicyOutlineOfAnyName(t *testing.T) {
	tests := []struct {
		name     string
		policies Policies
		reading  func(Policies) PolicyReading
		want     PolicyOutline
	}{
		{name: "when ParsePolicyOutline with any name the project has no policy of then returns it as absent", policies: Policies{{ID: "unit-tests"}}, reading: func(policies Policies) PolicyReading {
			return PoliciesRead{Policies: policies}
		}, want: UntoldPolicy("absent")},
		{name: "when ParsePolicyOutline with any name and policies that could not be read then returns it as unread", reading: func(Policies) PolicyReading {
			return PoliciesUnread{}
		}, want: UntoldPolicy("unread")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(name Word) bool {
				got := ParsePolicyOutline(NamedPolicy{Name: name}, func() PolicyReading {
					return tt.reading(tt.policies)
				})
				return reflect.DeepEqual(got, tt.want)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
