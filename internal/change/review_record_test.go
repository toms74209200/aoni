//go:build small

package change

import (
	"encoding/json"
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
			want := ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: tree}}
			input, err := json.Marshal(map[string]any{"findings": []any{}, "tree": tree})
			if err != nil {
				return false
			}
			got, err := ParseRecord(input, FirstRound{})
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseRecord with the record of any kept tree under any direction then returns the record", property: func(id [20]byte, fix string, first rune, direction uint16) bool {
			want := ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: string(first) + fix}}}, Saw: Kept{Tree: Tree(fmt.Sprintf("%x", id))}, Direction: NextDirection(direction)}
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
		{name: "when ParseRecord with a review recorded before aoni kept its tree then returns it with no tree kept", content: `{"findings":[{"severity":"nit","fix":"f"}]}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Unkept{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a tree then returns it kept", content: `{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a must finding that repeats a must finding of the latest review then returns it", content: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"c"}],"evidence":"e","fix":"f","repeats":1}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "c", Part: WholeCommit{}}}, Evidence: "e", Fix: "f"}}}, Saw: Unkept{}}, want: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "c", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: 1}}}, Saw: Unkept{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a must finding that repeats in the first round then returns an error naming it", content: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"c"}],"evidence":"e","fix":"f","repeats":1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats 1 names no must finding of the latest review`},
		{name: "when ParseRecord with a direction then returns the review made under it", content: `{"direction":3,"findings":[]}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Direction: 3}, wantErr: `<nil>`},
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
		{name: "when MarshalJSON with a kept tree then returns the findings with the tree", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "c", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: 1}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, want: `{"direction":0,"findings":[{"severity":"must","policy":"p","at":[{"commit":"c"}],"evidence":"e","fix":"f","repeats":1}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with no tree kept then returns the findings with the direction alone", record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}}, want: `{"direction":0,"findings":[]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a later direction then returns the findings with the direction", record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}, Direction: 2}, want: `{"direction":2,"findings":[]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a finding of no severity then returns an error", record: ReviewRecord{Review: Review{Findings: []Finding{nil}}, Saw: Unkept{}}, want: ``, wantErr: `the review cannot be recorded: json: error calling MarshalJSON for type *change.Review: the finding <nil> has no severity`},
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
		{name: "when Listing with a finding closed twice then returns each finding with its last settlement", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p"}, Nit{Fix: "f"}}}, closed: []Resolution{{ID: 2, Settlement: Accepted{}}, {ID: 2, Settlement: Declined{}}}}, want: []Listed{{ID: 1, Finding: Must{Policy: "p"}, Standing: Unresolved{}}, {ID: 2, Finding: Nit{Fix: "f"}, Standing: Declined{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.record.Listing(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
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
			return ReviewRecord{Saw: Kept{Tree: seen}}.Span(created, head) == Span{From: seen, To: head}
		}},
		{name: "when Span with a review that kept no tree then returns the change from the tree the branch was created from to the head", property: func(created Tree, head Tree) bool {
			return ReviewRecord{Saw: Unkept{}}.Span(created, head) == Span{From: created, To: head}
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
