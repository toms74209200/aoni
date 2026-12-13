//go:build small

package cli

import (
	"bytes"
	"errors"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		branch  func() ([]byte, error)
		want    string
		wantErr bool
	}{
		{name: "when Run with next on a branch then returns the state Scoping as JSON", args: []string{"next"}, branch: func() ([]byte, error) { return []byte("add-greeting\n"), nil }, want: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next where git fails then returns an error", args: []string{"next"}, branch: func() ([]byte, error) { return nil, errors.New("exit status 128") }, wantErr: true},
		{name: "when Run with next where git prints no branch then returns an error", args: []string{"next"}, branch: func() ([]byte, error) { return []byte("\n"), nil }, wantErr: true},
		{name: "when Run with no command then returns an error", args: []string{}, branch: func() ([]byte, error) { return []byte("add-greeting\n"), nil }, wantErr: true},
		{name: "when Run with an unknown command then returns an error", args: []string{"status"}, branch: func() ([]byte, error) { return []byte("add-greeting\n"), nil }, wantErr: true},
		{name: "when Run with next followed by more arguments then returns an error", args: []string{"next", "now"}, branch: func() ([]byte, error) { return []byte("add-greeting\n"), nil }, wantErr: true},
		{name: "when Run with an undefined flag then returns an error", args: []string{"-x", "next"}, branch: func() ([]byte, error) { return []byte("add-greeting\n"), nil }, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer

			err := Run(tt.args, tt.branch, &stdout)

			if (err != nil) != tt.wantErr || stdout.String() != tt.want {
				t.Errorf("got %q, %v, want %q, error %v", stdout.String(), err, tt.want, tt.wantErr)
			}
		})
	}
}
