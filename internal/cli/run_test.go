//go:build small

package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/quick"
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
		head            func() (string, string, error)
		want            string
		wantErr         bool
		offChangeBranch bool
	}{
		{name: "when Run with next on a change branch then returns the state Scoping as JSON", args: []string{"next"}, head: func() (string, string, error) { return "add-greeting\n", "trunk\n", nil }, want: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next on the default branch then returns an error off a change branch", args: []string{"next"}, head: func() (string, string, error) { return "trunk\n", "trunk\n", nil }, wantErr: true, offChangeBranch: true},
		{name: "when Run with next on a detached HEAD then returns an error off a change branch", args: []string{"next"}, head: func() (string, string, error) { return "", "trunk\n", nil }, wantErr: true, offChangeBranch: true},
		{name: "when Run with next outside a repository then returns an error", args: []string{"next"}, head: func() (string, string, error) { return "", "", errors.New("exit status 128") }, wantErr: true},
		{name: "when Run with no command then returns an error", args: []string{}, head: func() (string, string, error) { return "add-greeting\n", "", nil }, wantErr: true},
		{name: "when Run with an unknown command then returns an error", args: []string{"status"}, head: func() (string, string, error) { return "add-greeting\n", "", nil }, wantErr: true},
		{name: "when Run with next followed by more arguments then returns an error", args: []string{"next", "now"}, head: func() (string, string, error) { return "add-greeting\n", "", nil }, wantErr: true},
		{name: "when Run with an undefined flag then returns an error", args: []string{"-x", "next"}, head: func() (string, string, error) { return "add-greeting\n", "", nil }, wantErr: true},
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
