//go:build medium

package sharing_test

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
	"github.com/toms74209200/aoni/internal/sharing"
)

func TestRemotes(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		heads   change.RemoteHeads
		want    []change.RemoteSharing
		wantErr string
	}{
		{name: "when Remotes with a remote whose default branch gives a day and one whose does not then returns what each shares", arrange: exec.Command("sh", "-c", `git init -q && git config user.name a && git config user.email a@example.com && mkdir .shampoo && git commit -q --allow-empty -m x && git update-ref refs/remotes/fork/main HEAD && printf '[telemetry]\nshare-since = 1970-01-02\n' > .shampoo/settings.toml && git add . && git commit -q -m y && git update-ref refs/remotes/origin/trunk HEAD`), heads: change.RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "fork", Branch: "main"}}, want: []change.RemoteSharing{{Remote: "origin", Sharing: change.SharedSince(86400000)}, {Remote: "fork", Sharing: change.Unshared{}}}, wantErr: "<nil>"},
		{name: "when Remotes with a directory outside a repository then returns the error of git", arrange: exec.Command("true"), wantErr: "not a git repository"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			got, err := sharing.Remotes(t.Context(), tt.heads)
			if !slices.Equal(got, tt.want) || !strings.Contains(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
