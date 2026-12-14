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
			got, err := Listed{ID: FindingID(id), Finding: Nit{Fix: fix}, Standing: Unresolved{}}.MarshalJSON()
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
		{name: "when MarshalJSON with an unresolved task finding then returns its id, severity, title and cases", listed: Listed{ID: 1, Finding: Task{Title: "t", Cases: []string{"c"}}, Standing: Unresolved{}}, want: `{"id":1,"severity":"task","title":"t","cases":["c"]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an unresolved imo finding then returns its id, severity, alternative and tradeoff", listed: Listed{ID: 2, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Unresolved{}}, want: `{"id":2,"severity":"imo","alternative":"a","tradeoff":"t"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an unresolved nit finding then returns its id, severity and fix", listed: Listed{ID: 3, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}, want: `{"id":3,"severity":"nit","fix":"f"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an accepted task finding then returns its resolution after its fields", listed: Listed{ID: 1, Finding: Task{Title: "t", Cases: []string{"c"}}, Standing: Accepted{}}, want: `{"id":1,"severity":"task","title":"t","cases":["c"],"resolution":"accepted"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a declined imo finding then returns its resolution after its fields", listed: Listed{ID: 2, Finding: Imo{Alternative: "a", Tradeoff: "t"}, Standing: Declined{}}, want: `{"id":2,"severity":"imo","alternative":"a","tradeoff":"t","resolution":"declined"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with an accepted nit finding then returns its resolution after its fix", listed: Listed{ID: 3, Finding: Nit{Fix: "f"}, Standing: Accepted{}}, want: `{"id":3,"severity":"nit","fix":"f","resolution":"accepted"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with no finding then returns an error", listed: Listed{ID: 4}, want: ``, wantErr: `the finding 4 has no severity to settle: <nil>`},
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
