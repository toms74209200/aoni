//go:build small

package change

import (
	"fmt"
	"slices"
	"testing"
)

func TestParseTelemetryRefs(t *testing.T) {
	tests := []struct {
		name        string
		listed      string
		want        TelemetryRefs
		wantCommits string
	}{
		{name: "when ParseTelemetryRefs with no ref then returns none", listed: "", want: TelemetryRefs{}, wantCommits: ""},
		{name: "when ParseTelemetryRefs with refs at a commit then at a file then at a tag then returns the commit of the first alone", listed: "refs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/b blob b1\nrefs/aoni/telemetry/2026-12/c tag t1\nrefs/aoni/telemetry/2026-12/d commit c200000000000000000000000000000000000000\n", want: TelemetryRefs{
			{Name: "refs/aoni/telemetry/2026-12/a", Tip: AtCommit{Commit: "c100000000000000000000000000000000000000"}},
			{Name: "refs/aoni/telemetry/2026-12/b", Tip: AtNoCommit{}},
			{Name: "refs/aoni/telemetry/2026-12/c", Tip: AtNoCommit{}},
			{Name: "refs/aoni/telemetry/2026-12/d", Tip: AtCommit{Commit: "c200000000000000000000000000000000000000"}},
		}, wantCommits: "c100000000000000000000000000000000000000\nc200000000000000000000000000000000000000\n"},
		{name: "when ParseTelemetryRefs with a ref in a repository of SHA-256 objects then returns its commit", listed: "refs/aoni/telemetry/2026-12/a commit c300000000000000000000000000000000000000000000000000000000000000\n", want: TelemetryRefs{{Name: "refs/aoni/telemetry/2026-12/a", Tip: AtCommit{Commit: "c300000000000000000000000000000000000000000000000000000000000000"}}}, wantCommits: "c300000000000000000000000000000000000000000000000000000000000000\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTelemetryRefs(tt.listed)
			if err != nil || !slices.Equal(got, tt.want) || got.Commits() != tt.wantCommits {
				t.Errorf("got %v with the commits %q, %v, want %v with %q", got, got.Commits(), err, tt.want, tt.wantCommits)
			}
		})
	}
}

func TestParseTelemetryRefsWithNoCommit(t *testing.T) {
	tests := []struct {
		name    string
		listed  string
		wantErr string
	}{
		{name: "when ParseTelemetryRefs with a ref at a commit of no object id then returns an error naming the ref", listed: "refs/aoni/telemetry/2026-12/a commit c1\n", wantErr: `git told no commit of the ref refs/aoni/telemetry/2026-12/a: "c1" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := ParseTelemetryRefs(tt.listed); fmt.Sprint(err) != tt.wantErr || got != nil {
				t.Errorf("got %v, %v, want %s alone", got, err, tt.wantErr)
			}
		})
	}
}
