//go:build small

package cli

import (
	"bytes"
	"errors"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		repository func() error
		want       string
		wantErr    bool
	}{
		{name: "when Run with next in a repository then returns the state Scoping as JSON", args: []string{"next"}, repository: func() error { return nil }, want: "{\"state\":\"Scoping\"}\n"},
		{name: "when Run with next outside a repository then returns an error", args: []string{"next"}, repository: func() error { return errors.New("exit status 128") }, wantErr: true},
		{name: "when Run with no command then returns an error", args: []string{}, repository: func() error { return nil }, wantErr: true},
		{name: "when Run with an unknown command then returns an error", args: []string{"status"}, repository: func() error { return nil }, wantErr: true},
		{name: "when Run with next followed by more arguments then returns an error", args: []string{"next", "now"}, repository: func() error { return nil }, wantErr: true},
		{name: "when Run with an undefined flag then returns an error", args: []string{"-x", "next"}, repository: func() error { return nil }, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer

			err := Run(tt.args, tt.repository, &stdout)

			if (err != nil) != tt.wantErr || stdout.String() != tt.want {
				t.Errorf("got %q, %v, want %q, error %v", stdout.String(), err, tt.want, tt.wantErr)
			}
		})
	}
}
