//go:build small

package change

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseRecordProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRecord with any tree then returns the review with the tree kept", property: func(id [20]byte) bool {
			tree := Tree(fmt.Sprintf("%x", id))
			want := ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: tree}, Convergence: Converging{}}
			input, err := json.Marshal(map[string]any{"findings": []any{}, "tree": tree})
			if err != nil {
				return false
			}
			got, err := ParseRecord(input, FirstRound{})
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseRecord with the record of any kept tree under any direction then returns the record", property: func(id [20]byte, fix string, first rune, direction uint16) bool {
			want := ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: Word("w" + string(first) + fix)}}}, Saw: Kept{Tree: Tree(fmt.Sprintf("%x", id))}, Direction: NextDirection(direction), Convergence: Converging{}}
			content, err := json.Marshal(want)
			if err != nil {
				return false
			}
			got, err := ParseRecord(content, FirstRound{})
			return err == nil && reflect.DeepEqual(got, want)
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

func TestParseRecord(t *testing.T) {
	tests := []struct {
		name    string
		content string
		latest  Latest
		want    ReviewRecord
		wantErr string
	}{
		{name: "when ParseRecord with a review recorded before aoni kept its tree then returns it with no tree kept", content: `{"findings":[{"severity":"nit","fix":"f"}]}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Unkept{}, Convergence: Converging{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a tree then returns it kept", content: `{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a must finding that repeats a must finding of the latest review then returns it", content: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","repeats":1}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}, Convergence: Converging{}}, want: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsUndisputed(1)}}}, Saw: Unkept{}, Convergence: Converging{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a must finding that repeats a disputed must finding of the latest review then returns it repeating a disputed one", content: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","repeats":2}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}, Must{Policy: "p", Repeats: RepeatsNothing{}}}}, disputes: []disputed{{id: 2, dispute: Dispute{Reason: "r"}}}}, want: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsDisputed(2)}}}, Saw: Unkept{}, Convergence: Converging{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a must finding that repeats a must finding kept after a dispute then returns it repeating a disputed one", content: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","repeats":1}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsDisputed(1)}}}, disputes: []disputed{{id: 1, dispute: KeptAfterDispute{}}}}, want: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsDisputed(1)}}}, Saw: Unkept{}, Convergence: Converging{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a must finding that repeats in the first round then returns an error naming it", content: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","repeats":1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats 1 names no must finding of the latest review`},
		{name: "when ParseRecord with a direction then returns the review made under it", content: `{"direction":3,"findings":[]}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Direction: 3, Convergence: Converging{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a review that did not converge then returns it diverged naming the policies", content: `{"direction":1,"diverged":{"policies":["p","q"]},"findings":[]}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Direction: 1, Convergence: Diverged{Policies: []string{"p", "q"}}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a divergence that is not an object then returns an error naming it", content: `{"diverged":["p"],"findings":[]}`, latest: FirstRound{}, wantErr: `diverged is not one JSON object: `},
		{name: "when ParseRecord with a divergence that is null then returns an error naming it", content: `{"diverged":null,"findings":[]}`, latest: FirstRound{}, wantErr: `diverged is not one JSON object: null`},
		{name: "when ParseRecord with a divergence that names no policies then returns an error naming it", content: `{"diverged":{},"findings":[]}`, latest: FirstRound{}, wantErr: `diverged lacks "policies"`},
		{name: "when ParseRecord with a divergence of no policy then returns an error naming it", content: `{"diverged":{"policies":[]},"findings":[]}`, latest: FirstRound{}, wantErr: `diverged.policies holds no policy`},
		{name: "when ParseRecord with a divergence of a key besides the policies then returns an error naming it", content: `{"diverged":{"policies":["p"],"budget":5},"findings":[]}`, latest: FirstRound{}, wantErr: `diverged.budget is not a field of the verdict of a review that did not converge`},
		{name: "when ParseRecord with a negative direction then returns an error naming it", content: `{"direction":-1,"findings":[]}`, latest: FirstRound{}, wantErr: `direction is -1, not a direction from 0`},
		{name: "when ParseRecord with a direction that is a string then returns an error naming it", content: `{"direction":"1","findings":[]}`, latest: FirstRound{}, wantErr: `direction is of the wrong type: `},
		{name: "when ParseRecord with a tree that is not an object id then returns an error naming it", content: `{"findings":[],"tree":"t"}`, latest: FirstRound{}, wantErr: `tree: "t" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseRecord with a tree that is a number then returns an error naming it", content: `{"findings":[],"tree":1}`, latest: FirstRound{}, wantErr: `tree is of the wrong type: `},
		{name: "when ParseRecord with a tree but no findings then returns an error naming the findings", content: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, latest: FirstRound{}, wantErr: `the review lacks "findings"`},
		{name: "when ParseRecord with a key besides the findings and the tree then returns an error naming it", content: `{"findings":[],"verdict":"ok"}`, latest: FirstRound{}, wantErr: `verdict is not a field of the review`},
		{name: "when ParseRecord with content that is not JSON then returns an error", content: `findings: []`, latest: FirstRound{}, wantErr: `the review is not one JSON object: `},
		{name: "when ParseRecord with JSON null then returns an error", content: `null`, latest: FirstRound{}, wantErr: `the review is not one JSON object: null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRecord([]byte(tt.content), tt.latest)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReviewRecordMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		record  ReviewRecord
		want    string
		wantErr string
	}{
		{name: "when MarshalJSON with a kept tree then returns the findings with the tree", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsUndisputed(1)}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}, Convergence: Converging{}}, want: `{"direction":0,"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","repeats":1}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with no tree kept then returns the findings with the direction alone", record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Convergence: Converging{}}, want: `{"direction":0,"findings":[]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a later direction then returns the findings with the direction", record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Direction: 2, Convergence: Converging{}}, want: `{"direction":2,"findings":[]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a review that did not converge then returns the findings with the policies it diverged on", record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Direction: 1, Convergence: Diverged{Policies: []string{"p", "q"}}}, want: `{"direction":1,"diverged":{"policies":["p","q"]},"findings":[]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a finding of no severity then returns an error", record: ReviewRecord{Review: Review{Findings: []Finding{nil}}, Saw: Unkept{}, Convergence: Converging{}}, want: ``, wantErr: `the review cannot be recorded: json: error calling MarshalJSON for type *change.Review: the finding <nil> has no severity`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.record.MarshalJSON()

			if string(got) != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReviewRecordListing(t *testing.T) {
	tests := []struct {
		name   string
		record ReviewRecord
		want   []Listed
	}{
		{name: "when Listing with a finding closed twice then returns each finding with its last settlement", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}, Nit{Fix: "f"}}}, closed: []Resolution{{ID: 2, Settlement: Accepted{}}, {ID: 2, Settlement: Declined{}}}, Convergence: Converging{}}, want: []Listed{{ID: 1, Finding: ListedMust{Must: Must{Policy: "p", Repeats: RepeatsNothing{}}, Dispute: Undisputed{}}, Standing: Unresolved{}}, {ID: 2, Finding: Nit{Fix: "f"}, Standing: Declined{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.record.Listing(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestReviewRecordDisputed(t *testing.T) {
	tests := []struct {
		name     string
		record   ReviewRecord
		disputes map[FindingID]LedgerRead
		want     []Listed
		wantRead []FindingID
		wantErr  string
	}{
		{name: "when Disputed with a dispute of a must finding then returns the record listing it disputed", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}, Nit{Fix: "f"}}}, Convergence: Converging{}}, disputes: map[FindingID]LedgerRead{1: Present{Content: []byte(`{"reason":"r"}`)}}, want: []Listed{{ID: 1, Finding: ListedMust{Must: Must{Policy: "p", Repeats: RepeatsNothing{}}, Dispute: Dispute{Reason: "r"}}, Standing: Unresolved{}}, {ID: 2, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}, wantRead: []FindingID{1}, wantErr: `<nil>`},
		{name: "when Disputed with no dispute recorded then returns the record listing every finding undisputed", record: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}, Must{Policy: "p", Repeats: RepeatsNothing{}}}}, Convergence: Converging{}}, disputes: map[FindingID]LedgerRead{2: Absent{}}, want: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}, {ID: 2, Finding: ListedMust{Must: Must{Policy: "p", Repeats: RepeatsNothing{}}, Dispute: Undisputed{}}, Standing: Unresolved{}}}, wantRead: []FindingID{2}, wantErr: `<nil>`},
		{name: "when Disputed with no must finding then returns the record reading no dispute", record: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Convergence: Converging{}}, disputes: map[FindingID]LedgerRead{}, want: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}, wantRead: nil, wantErr: `<nil>`},
		{name: "when Disputed with a dispute that cannot be read then returns an error naming the finding", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}}}, Convergence: Converging{}}, disputes: map[FindingID]LedgerRead{1: Unreadable{Err: errors.New("permission denied")}}, want: []Listed{}, wantRead: []FindingID{1}, wantErr: `cannot read the dispute of the finding 1: permission denied`},
		{name: "when Disputed with a dispute not in its shape then returns an error naming the finding", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}}}, Convergence: Converging{}}, disputes: map[FindingID]LedgerRead{1: Present{Content: []byte(`{}`)}}, want: []Listed{}, wantRead: []FindingID{1}, wantErr: `the dispute of the finding 1: the dispute lacks "reason"`},
		{name: "when Disputed with a dispute not read then returns an error naming the finding", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsNothing{}}}}, Convergence: Converging{}}, disputes: map[FindingID]LedgerRead{1: nil}, want: []Listed{}, wantRead: []FindingID{1}, wantErr: `the dispute of the finding 1 was not read: <nil>`},
		{name: "when Disputed with a must finding that repeats a disputed must finding then returns the record listing it kept without reading its dispute", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsDisputed(2)}}}, Convergence: Converging{}}, disputes: map[FindingID]LedgerRead{}, want: []Listed{{ID: 1, Finding: ListedMust{Must: Must{Policy: "p", Repeats: RepeatsDisputed(2)}, Dispute: KeptAfterDispute{}}, Standing: Unresolved{}}}, wantRead: nil, wantErr: `<nil>`},
		{name: "when Disputed with a must finding that repeats an undisputed must finding then returns the record listing its own dispute", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", Repeats: RepeatsUndisputed(1)}}}, Convergence: Converging{}}, disputes: map[FindingID]LedgerRead{1: Present{Content: []byte(`{"reason":"r"}`)}}, want: []Listed{{ID: 1, Finding: ListedMust{Must: Must{Policy: "p", Repeats: RepeatsUndisputed(1)}, Dispute: Dispute{Reason: "r"}}, Standing: Unresolved{}}}, wantRead: []FindingID{1}, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var read []FindingID

			got, err := tt.record.Disputed(func(id FindingID) LedgerRead {
				read = append(read, id)
				return tt.disputes[id]
			})

			if !reflect.DeepEqual(got.Listing(), tt.want) || !reflect.DeepEqual(read, tt.wantRead) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, %v, want %#v, %v, %s", got.Listing(), read, err, tt.want, tt.wantRead, tt.wantErr)
			}
		})
	}
}

func TestSeenProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Seen with the first round then returns that no tree was kept", property: func() bool {
			return FirstRound{}.Seen() == Saw(Unkept{})
		}},
		{name: "when Seen with a review that kept its tree then returns that tree", property: func(seen Tree) bool {
			return ReviewRecord{Saw: Kept{Tree: seen}, Convergence: Converging{}}.Seen() == Saw(Kept{Tree: seen})
		}},
		{name: "when Seen with a review that kept no tree then returns that no tree was kept", property: func() bool {
			return ReviewRecord{Saw: Unkept{}, Convergence: Converging{}}.Seen() == Saw(Unkept{})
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

func TestSpanProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Span with the first round then returns the change from the tree the branch was created from to the head", property: func(created Tree, head Tree) bool {
			return FirstRound{}.Span(created, head) == Span{From: created, To: head}
		}},
		{name: "when Span with a review that kept its tree then returns the change from that tree to the head", property: func(created Tree, seen Tree, head Tree) bool {
			return ReviewRecord{Saw: Kept{Tree: seen}, Convergence: Converging{}}.Span(created, head) == Span{From: seen, To: head}
		}},
		{name: "when Span with a review that kept no tree then returns the change from the tree the branch was created from to the head", property: func(created Tree, head Tree) bool {
			return ReviewRecord{Saw: Unkept{}, Convergence: Converging{}}.Span(created, head) == Span{From: created, To: head}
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
