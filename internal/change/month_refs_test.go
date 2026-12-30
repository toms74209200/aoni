//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParseMonthRefs(t *testing.T) {
	tests := []struct {
		name        string
		month       PastMonth
		fetched     GitRun
		told        GitRun
		want        MonthRefs
		wantErr     string
		wantFetched string
		wantAsked   string
	}{
		{name: "when ParseMonthRefs with archives and clones and a file then returns the commits of each and names the file", month: PastMonth{Month: "2026-10", Archives: []RemoteRef{{Object: "c100000000000000000000000000000000000000", Name: "refs/aoni/telemetry/2026-10/archive-A"}}, Clones: []RemoteRef{{Object: "c200000000000000000000000000000000000000", Name: "refs/aoni/telemetry/2026-10/B"}, {Object: "b1", Name: "refs/aoni/telemetry/2026-10/C"}}}, fetched: GitSucceeded{}, told: GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/archive-A commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/B commit c200000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/C blob b1\n"}, want: MonthRefs{Archives: []CommitRef{{Name: "refs/aoni/telemetry/2026-10/archive-A", Commit: "c100000000000000000000000000000000000000"}}, Clones: []CommitRef{{Name: "refs/aoni/telemetry/2026-10/B", Commit: "c200000000000000000000000000000000000000"}}, NoCommits: []string{"refs/aoni/telemetry/2026-10/C"}}, wantErr: "<nil>", wantFetched: "refs/aoni/telemetry/2026-10/archive-A\nrefs/aoni/telemetry/2026-10/B\nrefs/aoni/telemetry/2026-10/C\n", wantAsked: "c100000000000000000000000000000000000000 refs/aoni/telemetry/2026-10/archive-A\nc200000000000000000000000000000000000000 refs/aoni/telemetry/2026-10/B\nb1 refs/aoni/telemetry/2026-10/C\n"},
		{name: "when ParseMonthRefs with refs that cannot be fetched then returns the error asking for no object", month: PastMonth{Clones: []RemoteRef{{Object: "c1", Name: "refs/aoni/telemetry/2026-10/A"}}}, fetched: GitExited{Command: "fetch", Code: 128, Told: "no route"}, wantErr: "git fetch: exit status 128: no route", wantFetched: "refs/aoni/telemetry/2026-10/A\n"},
		{name: "when ParseMonthRefs with a git that tells no object then returns the error", month: PastMonth{Clones: []RemoteRef{{Object: "c1", Name: "refs/aoni/telemetry/2026-10/A"}}}, fetched: GitSucceeded{}, told: GitUnfinished{Err: errors.New("git cat-file: killed")}, wantErr: "git cat-file: killed", wantFetched: "refs/aoni/telemetry/2026-10/A\n", wantAsked: "c1 refs/aoni/telemetry/2026-10/A\n"},
		{name: "when ParseMonthRefs with a commit of no object id then returns the error", month: PastMonth{Clones: []RemoteRef{{Object: "c1", Name: "refs/aoni/telemetry/2026-10/A"}}}, fetched: GitSucceeded{}, told: GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c1\n"}, wantErr: `git told no commit of the ref refs/aoni/telemetry/2026-10/A: "c1" is not a hex object id of 40 or 64 digits`, wantFetched: "refs/aoni/telemetry/2026-10/A\n", wantAsked: "c1 refs/aoni/telemetry/2026-10/A\n"},
		{name: "when ParseMonthRefs with an object that was gone by the fetch then returns an error", month: PastMonth{Clones: []RemoteRef{{Object: "c1", Name: "refs/aoni/telemetry/2026-10/A"}}}, fetched: GitSucceeded{}, told: GitSucceeded{Printed: "c1 missing\n"}, wantErr: "git does not have what the refs pointed at when they were read", wantFetched: "refs/aoni/telemetry/2026-10/A\n", wantAsked: "c1 refs/aoni/telemetry/2026-10/A\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var fetched, asked string
			got, err := ParseMonthRefs(tt.month, func(refs string) GitRun {
				fetched += refs
				return tt.fetched
			}, func(objects string) GitRun {
				asked += objects
				return tt.told
			})
			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr || fetched != tt.wantFetched || asked != tt.wantAsked {
				t.Errorf("got %+v, %v fetching %q asking %q, want %+v, %s fetching %q asking %q", got, err, fetched, asked, tt.want, tt.wantErr, tt.wantFetched, tt.wantAsked)
			}
		})
	}
}
