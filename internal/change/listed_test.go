//go:build small

package change

import (
	"encoding/json"
	"fmt"
	"testing"
	"testing/quick"
)

func TestListedMarshalJSONProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when MarshalJSON with a listed nit finding then returns its id beside its severity and fix", property: func(id uint16, fix string) bool {
			got, err := Listed{ID: FindingID(id), Finding: Nit{Fix: Word(fix)}, Standing: Unresolved{}}.MarshalJSON()
			want, wantErr := json.Marshal(map[string]any{"id": id, "severity": "nit", "fix": fix})
			var gotFields, wantFields map[string]any
			return err == nil && wantErr == nil && json.Unmarshal(got, &gotFields) == nil && json.Unmarshal(want, &wantFields) == nil && fmt.Sprint(gotFields) == fmt.Sprint(wantFields)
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

func TestListedMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		listed  Listed
		want    string
		wantErr string
	}{
		{name: "when MarshalJSON with an unresolved task finding then returns its id, severity, title and cases", listed: Listed{ID: 1, Finding: Task{Title: "t", Cases: []Word{"c"}}, Standing: Unresolved{}}, want: `{"cases":["c"],"id":1,"severity":"task","title":"t"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an unresolved imo finding then returns its id, severity, alternative and tradeoff", listed: Listed{ID: 2, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Unresolved{}}, want: `{"alternative":"a","id":2,"severity":"imo","tradeoff":"t"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an unresolved nit finding then returns its id, severity and fix", listed: Listed{ID: 3, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}, want: `{"fix":"f","id":3,"severity":"nit"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an accepted task finding then returns its resolution beside its fields", listed: Listed{ID: 1, Finding: Task{Title: "t", Cases: []Word{"c"}}, Standing: Accepted{}}, want: `{"cases":["c"],"id":1,"resolution":"accepted","severity":"task","title":"t"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a declined imo finding then returns its resolution beside its fields", listed: Listed{ID: 2, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Declined{}}, want: `{"alternative":"a","id":2,"resolution":"declined","severity":"imo","tradeoff":"t"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a disputed must finding then returns its dispute beside its fields", listed: Listed{ID: 1, Finding: ListedMust{Must: Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}, Dispute: Dispute{Reason: "r"}}, Standing: Unresolved{}}, want: `{"at":[{"commit":"abcdef0"}],"dispute":"r","evidence":"e","fix":"f","id":1,"policy":"p","severity":"must"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a must finding kept after a dispute then returns it kept beside its fields", listed: Listed{ID: 1, Finding: ListedMust{Must: Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsDisputed(2)}, Dispute: KeptAfterDispute{}}, Standing: Unresolved{}}, want: `{"at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","id":1,"kept":true,"policy":"p","repeats":2,"severity":"must"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an undisputed must finding then returns no dispute", listed: Listed{ID: 1, Finding: ListedMust{Must: Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}, Dispute: Undisputed{}}, Standing: Unresolved{}}, want: `{"at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","id":1,"policy":"p","severity":"must"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an accepted nit finding then returns its resolution beside its fix", listed: Listed{ID: 3, Finding: Nit{Fix: "f"}, Standing: Accepted{}}, want: `{"fix":"f","id":3,"resolution":"accepted","severity":"nit"}`, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.listed.MarshalJSON()

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
