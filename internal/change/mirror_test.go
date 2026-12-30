//go:build small

package change

import (
	"slices"
	"testing"
)

func TestParseMirror(t *testing.T) {
	tests := []struct {
		name         string
		remote       string
		listed       string
		wantRefspecs string
		wantUntaken  []string
	}{
		{name: "when ParseMirror with no ref then returns all to be taken", remote: "origin", listed: "", wantRefspecs: "refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n", wantUntaken: []string{}},
		{name: "when ParseMirror with refs the clone holds as they are there then returns none untaken", remote: "origin", listed: "refs/aoni/remotes/origin/2026-12/a commit c100000000000000000000000000000000000000\nrefs/aoni/remotes/origin/2026-12/b blob b1\nrefs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/b blob b1\n", wantRefspecs: "refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n", wantUntaken: []string{}},
		{name: "when ParseMirror with a ref the clone alone holds then returns none untaken", remote: "origin", listed: "refs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\n", wantRefspecs: "refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n", wantUntaken: []string{}},
		{name: "when ParseMirror with a ref git refused to take as it holds other commits then returns it untaken", remote: "origin", listed: "refs/aoni/remotes/origin/2026-12/a commit c200000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\n", wantRefspecs: "refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n", wantUntaken: []string{"refs/aoni/telemetry/2026-12/a"}},
		{name: "when ParseMirror with a ref at a commit in the clone and at a file or a tag there then returns it neither to be taken nor taken", remote: "up/stream", listed: "refs/aoni/remotes/up/stream/2026-12/a blob b1\nrefs/aoni/remotes/up/stream/2026-12/b tag t1\nrefs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/b commit c100000000000000000000000000000000000000\n", wantRefspecs: "refs/aoni/remotes/up/stream/*:refs/aoni/telemetry/*\n^refs/aoni/remotes/up/stream/2026-12/a\n^refs/aoni/remotes/up/stream/2026-12/b\n", wantUntaken: []string{"refs/aoni/telemetry/2026-12/a", "refs/aoni/telemetry/2026-12/b"}},
		{name: "when ParseMirror with a ref at a file in the clone and at a commit there then returns it to be taken", remote: "origin", listed: "refs/aoni/remotes/origin/2026-12/a commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/a blob b1\n", wantRefspecs: "refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n", wantUntaken: []string{"refs/aoni/telemetry/2026-12/a"}},
		{name: "when ParseMirror with a ref the clone does not hold then returns it untaken", remote: "origin", listed: "refs/aoni/remotes/origin/2026-12 commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\n", wantRefspecs: "refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n", wantUntaken: []string{"refs/aoni/telemetry/2026-12"}},
		{name: "when ParseMirror with archives that went on or point at a file there then returns them neither to be taken nor taken", remote: "origin", listed: "refs/aoni/remotes/origin/2026-10/archive-a commit c200000000000000000000000000000000000000\nrefs/aoni/remotes/origin/2026-10/archive-b blob b1\nrefs/aoni/telemetry/2026-10/archive-a commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-b commit c100000000000000000000000000000000000000\n", wantRefspecs: "refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n^refs/aoni/remotes/origin/2026-10/archive-a\n^refs/aoni/remotes/origin/2026-10/archive-b\n", wantUntaken: []string{"refs/aoni/telemetry/2026-10/archive-a", "refs/aoni/telemetry/2026-10/archive-b"}},
		{name: "when ParseMirror with an archive the clone holds as it is there and one it holds at a file then returns all to be taken", remote: "origin", listed: "refs/aoni/remotes/origin/2026-10/archive-a commit c100000000000000000000000000000000000000\nrefs/aoni/remotes/origin/2026-10/archive-b commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-a commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-b blob b1\n", wantRefspecs: "refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n", wantUntaken: []string{"refs/aoni/telemetry/2026-10/archive-b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mirror, err := ParseMirror(tt.remote, tt.listed)
			if err != nil || mirror.Refspecs() != tt.wantRefspecs || !slices.Equal(mirror.Untaken(), tt.wantUntaken) {
				t.Errorf("got %q with %q untaken, %v, want %q with %q untaken", mirror.Refspecs(), mirror.Untaken(), err, tt.wantRefspecs, tt.wantUntaken)
			}
		})
	}
}
