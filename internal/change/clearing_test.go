//go:build small

package change

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParseClearing(t *testing.T) {
	tests := []struct {
		name        string
		remotes     []string
		holding     Holding
		listed      string
		listErr     error
		shown       map[string]string
		unshown     map[string]error
		broken      map[string]error
		updated     GitRun
		want        Clearing
		wantUpdates string
	}{
		{name: "when ParseClearing with a ref of a clone whose every line the archive holds then returns it deleted while it is as it was read", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 4\nb\na\n\n", "c100000000000000000000000000000000000000\n": "blob b1 3\na\nb\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}, wantUpdates: "delete refs/aoni/telemetry/2026-10/W c100000000000000000000000000000000000000\n"},
		{name: "when ParseClearing with a ref with a line the archive lacks then returns it lacking beside another deleted", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/V commit c200000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c200000000000000000000000000000000000000\n": "blob b1 4\na\nb\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{"refs/aoni/telemetry/2026-10/V"}}, wantUpdates: "delete refs/aoni/telemetry/2026-10/W c100000000000000000000000000000000000000\n"},
		{name: "when ParseClearing with the archive before whose every line the new one holds then returns it deleted", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-M commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 4\na\nb\n\n", "c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}, wantUpdates: "delete refs/aoni/telemetry/2026-10/archive-M c100000000000000000000000000000000000000\n"},
		{name: "when ParseClearing with a ref that a remote still has then returns nothing deleted", remotes: []string{"origin", "up/stream"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/remotes/up/stream/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}},
		{name: "when ParseClearing with a ref that a remote no longer asked had then returns it deleted", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/remotes/old/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}, wantUpdates: "delete refs/aoni/telemetry/2026-10/W c100000000000000000000000000000000000000\n"},
		{name: "when ParseClearing with an archive that is gone from the remotes as well then returns nothing deleted", remotes: []string{"origin"}, listed: "refs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}},
		{name: "when ParseClearing with an archive of another month then returns nothing deleted", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-11/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-11/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}},
		{name: "when ParseClearing with two archives of which the second holds every line then returns the ref deleted", remotes: []string{"origin", "up"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/remotes/up/2026-10/archive-O commit c800000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-O commit c800000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c800000000000000000000000000000000000000\n": "blob b1 4\na\nb\n\n", "c100000000000000000000000000000000000000\n": "blob b1 4\na\nb\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}, wantUpdates: "delete refs/aoni/telemetry/2026-10/W c100000000000000000000000000000000000000\n"},
		{name: "when ParseClearing with two archives that hold every line only together then returns the ref lacking", remotes: []string{"origin", "up"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/remotes/up/2026-10/archive-O commit c800000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-O commit c800000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c800000000000000000000000000000000000000\n": "blob b1 2\nb\n\n", "c100000000000000000000000000000000000000\n": "blob b1 4\na\nb\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{"refs/aoni/telemetry/2026-10/W"}}},
		{name: "when ParseClearing with a ref at a file then returns it deleted as it holds no line", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W blob b100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}, wantUpdates: "delete refs/aoni/telemetry/2026-10/W\n"},
		{name: "when ParseClearing with an archive at a file then returns the ref lacking", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N blob b100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N blob b100000000000000000000000000000000000000\n", shown: map[string]string{"c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{"refs/aoni/telemetry/2026-10/W"}}},
		{name: "when ParseClearing with a ref of no month then returns nothing deleted", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-00/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitSucceeded{}, want: Cleared{Lacking: []string{}}},
		{name: "when ParseClearing with a git that does not delete then returns the failure", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", shown: map[string]string{"c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n", "c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, updated: GitExited{Command: "update-ref", Code: 128, Told: "locked"}, want: ClearingFailed{Err: errors.New("git update-ref: exit status 128: locked")}, wantUpdates: "delete refs/aoni/telemetry/2026-10/W c100000000000000000000000000000000000000\n"},
		{name: "when ParseClearing with refs that cannot be listed then returns the failure", remotes: []string{"origin"}, listed: "", updated: GitSucceeded{}, listErr: errors.New("exit status 128"), want: ClearingFailed{Err: errors.New("exit status 128")}},
		{name: "when ParseClearing with a commit of no object id then returns the failure", remotes: []string{"origin"}, listed: "refs/aoni/telemetry/2026-10/W commit c1\n", updated: GitSucceeded{}, want: ClearingFailed{Err: errors.New("git told no commit of the ref refs/aoni/telemetry/2026-10/W: \"c1\" is not a hex object id of 40 or 64 digits")}},
		{name: "when ParseClearing with an archive that cannot be shown then returns the failure deleting nothing", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", updated: GitSucceeded{}, unshown: map[string]error{"c900000000000000000000000000000000000000\n": errors.New("no git")}, want: ClearingFailed{Err: errors.New("no git")}},
		{name: "when ParseClearing with an archive that cannot be read to its end then returns the failure deleting nothing", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", updated: GitSucceeded{}, broken: map[string]error{"c900000000000000000000000000000000000000\n": errors.New("exit status 128")}, want: ClearingFailed{Err: errors.New("git told an object no further than \"\": exit status 128")}},
		{name: "when ParseClearing with a ref that cannot be shown then returns the failure deleting nothing", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", updated: GitSucceeded{}, unshown: map[string]error{"c100000000000000000000000000000000000000\n": errors.New("no git")}, want: ClearingFailed{Err: errors.New("no git")}},
		{name: "when ParseClearing with a ref that cannot be read to its end then returns the failure deleting nothing", remotes: []string{"origin"}, listed: "refs/aoni/remotes/origin/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/W commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\n", updated: GitSucceeded{}, broken: map[string]error{"c100000000000000000000000000000000000000\n": errors.New("exit status 128")}, want: ClearingFailed{Err: errors.New("git told an object no further than \"\": exit status 128")}},
		{name: "when ParseClearing with a lock that cannot be held then returns the failure", remotes: []string{"origin"}, listed: "", updated: GitSucceeded{}, holding: Unheld{Err: errors.New("no answer within 10m0s")}, want: ClearingFailed{Err: errors.New("no answer within 10m0s")}},
		{name: "when ParseClearing with a lock that cannot be released then returns the failure", remotes: []string{"origin"}, listed: "", updated: GitSucceeded{}, holding: Held{Release: (*os.File)(nil).Close}, want: ClearingFailed{Err: errors.New("invalid argument")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updates strings.Builder
			released := false
			hold := func() Holding {
				if tt.holding != nil {
					return tt.holding
				}
				return Held{Release: func() error {
					released = true
					return nil
				}}
			}
			show := func(commits string) (io.Reader, error) {
				if err := tt.broken[commits]; err != nil {
					return iotest.ErrReader(err), nil
				}
				return strings.NewReader(tt.shown[commits]), tt.unshown[commits]
			}
			update := func(told string) GitRun {
				if released {
					t.Errorf("got %q updated after the lock was released", told)
				}
				updates.WriteString(told)
				return tt.updated
			}

			got := ParseClearing(tt.remotes, hold, func() ([]byte, error) { return []byte(tt.listed), tt.listErr }, show, update)

			if fmt.Sprint(reflect.TypeOf(got), got) != fmt.Sprint(reflect.TypeOf(tt.want), tt.want) || updates.String() != tt.wantUpdates || !released && tt.holding == nil {
				t.Errorf("got %T %v updating %q, want %T %v updating %q", got, got, updates.String(), tt.want, tt.want, tt.wantUpdates)
			}
		})
	}
}
