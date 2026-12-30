//go:build small

package change

import (
	"slices"
	"testing"
	"time"
)

func TestParseDispatch(t *testing.T) {
	tests := []struct {
		name       string
		sent       LastSending
		at         time.Time
		batch      Batch
		want       string
		wantRefs   []string
		wantTaken  string
		remote     string
		writer     string
		took       string
		tookCommit CommitID
	}{
		{name: "when ParseDispatch with nothing sent then returns a first commit for a new ref of the month in UTC", sent: NothingSent{}, at: time.Date(2027, 1, 1, 8, 59, 59, 0, time.FixedZone("JST", 9*60*60)), batch: Batch{Lines: []byte("x\n"), Holds: []Delivery{{Since: 0, Through: "A"}}}, want: "feature done\ncommit refs/aoni/sending\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 72\nAdd 31/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\nM 100644 inline 31/0001.jsonl\ndata 2\nx\n\nget-mark :1\nreset refs/aoni/sending\n\ndone\n", wantRefs: []string{"2026-12/new"}, remote: "up/stream", writer: "new", took: "2026-12/new", tookCommit: "c2", wantTaken: "update refs/aoni/sent/up/stream/2026-12/new c2\n"},
		{name: "when ParseDispatch with a sending of the same day then returns the next file on its commit for its ref then for a new one", sent: SentLast{Month: "2026-12", Writer: "old", Commit: "c1", Day: 31, Number: 9}, at: time.Unix(1798761599, 0), batch: Batch{Lines: []byte("x\n"), Holds: []Delivery{}}, want: "feature done\ncommit refs/aoni/sending\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 22\nAdd 31/0010.jsonl\n\n[]\n\nfrom c1\nM 100644 inline 31/0010.jsonl\ndata 2\nx\n\nget-mark :1\nreset refs/aoni/sending\n\ndone\n", wantRefs: []string{"2026-12/old", "2026-12/new"}, remote: "origin", writer: "new", took: "2026-12/old", tookCommit: "c2", wantTaken: "update refs/aoni/sent/origin/2026-12/old c2\n"},
		{name: "when ParseDispatch with a sending of another day of the month then returns the first file of the day on its commit", sent: SentLast{Month: "2026-12", Writer: "old", Commit: "c1", Day: 30, Number: 9}, at: time.Unix(1798761599, 0), batch: Batch{Lines: []byte("x\n"), Holds: []Delivery{}}, want: "feature done\ncommit refs/aoni/sending\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 22\nAdd 31/0001.jsonl\n\n[]\n\nfrom c1\nM 100644 inline 31/0001.jsonl\ndata 2\nx\n\nget-mark :1\nreset refs/aoni/sending\n\ndone\n", wantRefs: []string{"2026-12/old", "2026-12/new"}, remote: "origin", writer: "new", took: "2026-12/new", tookCommit: "c2", wantTaken: "update refs/aoni/sent/origin/2026-12/new c2\ndelete refs/aoni/sent/origin/2026-12/old\n"},
		{name: "when ParseDispatch with a sending of the same day of another month then returns a first commit for a new ref of the month", sent: SentLast{Month: "2026-10", Writer: "old", Commit: "c1", Day: 31, Number: 9}, at: time.Unix(1798761599, 0), batch: Batch{Lines: []byte("x\n"), Holds: []Delivery{}}, want: "feature done\ncommit refs/aoni/sending\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 22\nAdd 31/0001.jsonl\n\n[]\n\nM 100644 inline 31/0001.jsonl\ndata 2\nx\n\nget-mark :1\nreset refs/aoni/sending\n\ndone\n", wantRefs: []string{"2026-12/new"}, remote: "origin", writer: "new", took: "2026-12/new", tookCommit: "c2", wantTaken: "update refs/aoni/sent/origin/2026-12/new c2\ndelete refs/aoni/sent/origin/2026-10/old\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDispatch(tt.remote, tt.sent, tt.batch, tt.at, tt.writer)
			if err != nil || got.Stream != tt.want || !slices.Equal(got.Refs, tt.wantRefs) || got.Taken(tt.took, tt.tookCommit) != tt.wantTaken {
				t.Errorf("got %q for %q noting %q, %v, want %q for %q noting %q", got.Stream, got.Refs, got.Taken(tt.took, tt.tookCommit), err, tt.want, tt.wantRefs, tt.wantTaken)
			}
		})
	}
}
