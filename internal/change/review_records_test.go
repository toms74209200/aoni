//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestReviewRecords(t *testing.T) {
	tests := []struct {
		name        string
		reviewed    Count
		reviews     []LedgerRead
		resolved    map[ReviewIndex]Count
		resolutions map[ReviewIndex][]LedgerRead
		disputes    map[ReviewIndex]map[FindingID]LedgerRead
		want        ReviewRecords
		wantErr     error
	}{
		{name: "when reviewRecords with no review then returns no record", reviewed: Counted{}, want: ReviewRecords{}},
		{name: "when reviewRecords with a review of a must finding then returns it sent back without reading its resolutions", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, disputes: map[ReviewIndex]map[FindingID]LedgerRead{0: {1: Absent{}}}, want: ReviewRecords{SentBackRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}}},
		{name: "when reviewRecords with a review of a must finding disputed then returns it sent back with the dispute", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, disputes: map[ReviewIndex]map[FindingID]LedgerRead{0: {1: Present{Content: []byte(`{"reason":"g"}`)}}}, want: ReviewRecords{SentBackRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}, disputes: []disputed{{id: 1, dispute: Dispute{Reason: "g"}}}}}}},
		{name: "when reviewRecords with a review of no must finding then returns it settled by its resolutions", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`)}}, resolved: map[ReviewIndex]Count{0: Counted{Entries: 1}}, resolutions: map[ReviewIndex][]LedgerRead{0: {Present{Content: []byte(`{"id":2,"resolution":"declined"}`)}}}, want: ReviewRecords{SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Imo{Alternative: "a", Tradeoff: "t"}, Nit{Fix: "f"}}}, Saw: Unkept{}, Convergence: Converging{}, closed: []Resolution{{ID: 2, Settlement: Declined{}}}}}}},
		{name: "when reviewRecords with two reviews then returns both in order", reviewed: Counted{Entries: 2}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}, Present{Content: []byte(`{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`)}}, resolved: map[ReviewIndex]Count{0: Counted{}, 1: Counted{}}, want: ReviewRecords{SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Convergence: Converging{}}}, SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}}}},
		{name: "when reviewRecords with reviews that cannot be counted then returns the error", reviewed: Uncountable{Err: errors.New("permission denied")}, wantErr: errors.New("cannot count the reviews in the ledger: permission denied")},
		{name: "when reviewRecords with a review counted but absent then returns an error", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Absent{}}, wantErr: errors.New("the ledger is broken: it holds no review 0")},
		{name: "when reviewRecords with a review not in its shape then returns an error", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{}`)}}, wantErr: errors.New(`the ledger is broken: the review 0: the review lacks "findings"`)},
		{name: "when reviewRecords with a dispute that cannot be read then returns the error", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f"}]}`)}}, disputes: map[ReviewIndex]map[FindingID]LedgerRead{0: {1: Unreadable{Err: errors.New("permission denied")}}}, wantErr: errors.New("the ledger is broken: the review 0: cannot read the dispute of the finding 1: permission denied")},
		{name: "when reviewRecords with resolutions that cannot be counted then returns the error", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[]}`)}}, resolved: map[ReviewIndex]Count{0: Uncountable{Err: errors.New("permission denied")}}, wantErr: errors.New("cannot count the resolutions of the review 0 in the ledger: permission denied")},
		{name: "when reviewRecords with a resolution counted but absent then returns an error", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, resolved: map[ReviewIndex]Count{0: Counted{Entries: 1}}, resolutions: map[ReviewIndex][]LedgerRead{0: {Absent{}}}, wantErr: errors.New("the ledger is broken: it holds no resolution 0 of the review 0")},
		{name: "when reviewRecords with a resolution not in its shape then returns an error", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, resolved: map[ReviewIndex]Count{0: Counted{Entries: 1}}, resolutions: map[ReviewIndex][]LedgerRead{0: {Present{Content: []byte(`{"id":0,"resolution":"accepted"}`)}}}, wantErr: errors.New("the ledger is broken: the resolution 0 of the review 0: the id 0 names no finding: ids count the findings of the review from 1")},
		{name: "when reviewRecords with a resolution of a finding the review does not hold then returns an error", reviewed: Counted{Entries: 1}, reviews: []LedgerRead{Present{Content: []byte(`{"findings":[{"severity":"nit","fix":"f"}]}`)}}, resolved: map[ReviewIndex]Count{0: Counted{Entries: 1}}, resolutions: map[ReviewIndex][]LedgerRead{0: {Present{Content: []byte(`{"id":2,"resolution":"accepted"}`)}}}, wantErr: errors.New("the ledger is broken: the resolution 0 of the review 0 settles the finding 2, but the review holds 1 findings to settle")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := reviewRecords(tt.reviewed, func(index ReviewIndex) LedgerRead {
				return tt.reviews[index]
			}, func(index ReviewIndex) Count {
				return tt.resolved[index]
			}, func(review ReviewIndex, index ResolutionIndex) LedgerRead {
				return tt.resolutions[review][index]
			}, func(review ReviewIndex, id FindingID) LedgerRead {
				return tt.disputes[review][id]
			})

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReviewRecordsLatest(t *testing.T) {
	tests := []struct {
		name    string
		records ReviewRecords
		want    Latest
	}{
		{name: "when Latest with no record then returns the first round", records: ReviewRecords{}, want: FirstRound{}},
		{name: "when Latest with a record sent back last then returns its record", records: ReviewRecords{SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Convergence: Converging{}}}, SentBackRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}}}, want: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}},
		{name: "when Latest with a record settled last then returns its record", records: ReviewRecords{SentBackRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}, SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}, closed: []Resolution{{ID: 1, Settlement: Accepted{}}}}}}, want: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}, closed: []Resolution{{ID: 1, Settlement: Accepted{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.records.Latest()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestReviewReadRecorded(t *testing.T) {
	tests := []struct {
		name string
		read ReviewRead
		want ReviewRecord
	}{
		{name: "when Recorded with a record sent back then returns its record", read: SentBackRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}}, want: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}},
		{name: "when Recorded with a record settled then returns its record", read: SettledRecord{Record: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Diverged{Policies: []string{"functions"}}, closed: []Resolution{{ID: 1, Settlement: Declined{}}}}}, want: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Diverged{Policies: []string{"functions"}}, closed: []Resolution{{ID: 1, Settlement: Declined{}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.read.Recorded()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
