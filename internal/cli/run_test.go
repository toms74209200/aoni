//go:build small

package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/quick"

	"github.com/toms74209200/aoni/internal/change"
)

func TestOffChangeBranchError(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Error with any place then returns a message naming the place", property: func(where string) bool {
			return strings.Contains(OffChangeBranchError{Where: where}.Error(), where)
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

func TestRun(t *testing.T) {
	tests := []struct {
		name            string
		args            []string
		head            func() (change.Branches, error)
		want            string
		wantErr         bool
		offChangeBranch bool
	}{
		{name: "when Run with next on a change branch then returns the state Scoping as JSON", args: []string{"next"}, head: func() (change.Branches, error) {
			return change.Branches{Current: "add-greeting", RemoteHead: "trunk"}, nil
		}, want: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next on the default branch then returns an error off a change branch", args: []string{"next"}, head: func() (change.Branches, error) { return change.Branches{Current: "trunk", RemoteHead: "trunk"}, nil }, wantErr: true, offChangeBranch: true},
		{name: "when Run with next on a detached HEAD then returns an error off a change branch", args: []string{"next"}, head: func() (change.Branches, error) { return change.Branches{RemoteHead: "trunk"}, nil }, wantErr: true, offChangeBranch: true},
		{name: "when Run with next outside a repository then returns an error", args: []string{"next"}, head: func() (change.Branches, error) { return change.Branches{}, errors.New("exit status 128") }, wantErr: true},
		{name: "when Run with no command then returns an error", args: []string{}, head: func() (change.Branches, error) { return change.Branches{Current: "add-greeting"}, nil }, wantErr: true},
		{name: "when Run with an unknown command then returns an error", args: []string{"status"}, head: func() (change.Branches, error) { return change.Branches{Current: "add-greeting"}, nil }, wantErr: true},
		{name: "when Run with next followed by more arguments then returns an error", args: []string{"next", "now"}, head: func() (change.Branches, error) { return change.Branches{Current: "add-greeting"}, nil }, wantErr: true},
		{name: "when Run with an undefined flag then returns an error", args: []string{"-x", "next"}, head: func() (change.Branches, error) { return change.Branches{Current: "add-greeting"}, nil }, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer

			err := Run(tt.args, tt.head, &stdout)

			var off OffChangeBranchError
			if (err != nil) != tt.wantErr || errors.As(err, &off) != tt.offChangeBranch || stdout.String() != tt.want {
				t.Errorf("got %q, %v, want %q, error %v, off a change branch %v", stdout.String(), err, tt.want, tt.wantErr, tt.offChangeBranch)
			}
		})
	}
}
