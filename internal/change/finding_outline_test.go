//go:build small

package change

import (
	"encoding/json"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseFindingOutline(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    FindingOutline
		wantErr bool
	}{
		{name: "when ParseFindingOutline with a must finding that repeats none then returns it with its policy", content: `{"id":1,"severity":"must","policy":"tests"}`, want: MustOutline{ID: 1, Policy: "tests", Repeats: RepeatsNothing{}}},
		{name: "when ParseFindingOutline with a must finding left unfixed then returns the finding it repeats", content: `{"id":1,"severity":"must","policy":"tests","repeats":2}`, want: MustOutline{ID: 1, Policy: "tests", Repeats: RepeatsUndisputed(2)}},
		{name: "when ParseFindingOutline with a must finding kept after a dispute then returns the disputed finding it repeats", content: `{"id":1,"severity":"must","policy":"tests","repeats":2,"kept":true}`, want: MustOutline{ID: 1, Policy: "tests", Repeats: RepeatsDisputed(2)}},
		{name: "when ParseFindingOutline with a task finding then returns it", content: `{"id":3,"severity":"task"}`, want: LesserOutline{ID: 3, Severity: "task"}},
		{name: "when ParseFindingOutline with an imo finding then returns it", content: `{"id":3,"severity":"imo"}`, want: LesserOutline{ID: 3, Severity: "imo"}},
		{name: "when ParseFindingOutline with a nit finding then returns it", content: `{"id":3,"severity":"nit"}`, want: LesserOutline{ID: 3, Severity: "nit"}},
		{name: "when ParseFindingOutline with a must finding of no policy then returns an error", content: `{"id":1,"severity":"must"}`, wantErr: true},
		{name: "when ParseFindingOutline with a must finding kept that repeats none then returns an error", content: `{"id":1,"severity":"must","policy":"tests","kept":true}`, wantErr: true},
		{name: "when ParseFindingOutline with a nit finding of a policy then returns an error", content: `{"id":1,"severity":"nit","policy":"tests"}`, wantErr: true},
		{name: "when ParseFindingOutline with a nit finding that repeats one then returns an error", content: `{"id":1,"severity":"nit","repeats":2}`, wantErr: true},
		{name: "when ParseFindingOutline with a nit finding kept then returns an error", content: `{"id":1,"severity":"nit","kept":true}`, wantErr: true},
		{name: "when ParseFindingOutline with an unknown severity then returns an error", content: `{"id":1,"severity":"want"}`, wantErr: true},
		{name: "when ParseFindingOutline with no id then returns an error", content: `{"severity":"task"}`, wantErr: true},
		{name: "when ParseFindingOutline with a negative id then returns an error", content: `{"id":-1,"severity":"must","policy":"tests"}`, wantErr: true},
		{name: "when ParseFindingOutline with a must finding that repeats the finding 0 then returns an error", content: `{"id":1,"severity":"must","policy":"tests","repeats":0}`, wantErr: true},
		{name: "when ParseFindingOutline with a must finding kept that repeats the finding 0 then returns an error", content: `{"id":1,"severity":"must","policy":"tests","repeats":0,"kept":true}`, wantErr: true},
		{name: "when ParseFindingOutline with a must finding of an empty policy then returns an error", content: `{"id":1,"severity":"must","policy":""}`, wantErr: true},
		{name: "when ParseFindingOutline with a must finding of a name no policy has then returns an error", content: `{"id":1,"severity":"must","policy":"Unit tests"}`, wantErr: true},
		{name: "when ParseFindingOutline with no object then returns an error", content: `[]`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseFindingOutline([]byte(tt.content))

			if !reflect.DeepEqual(got, tt.want) || (err != nil) != tt.wantErr {
				t.Errorf("got %#v, %v, want %#v, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseFindingOutlineMarshalled(t *testing.T) {
	tests := []struct {
		name    string
		first   FindingID
		outline func(id FindingID, repeats FindingID) FindingOutline
	}{
		{name: "when ParseFindingOutline with a must finding marshalled then returns it", first: 1, outline: func(id FindingID, _ FindingID) FindingOutline {
			return MustOutline{ID: id, Policy: "unit-tests", Repeats: RepeatsNothing{}}
		}},
		{name: "when ParseFindingOutline with a must finding left unfixed marshalled then returns it", first: 1, outline: func(id FindingID, repeats FindingID) FindingOutline {
			return MustOutline{ID: id, Policy: "unit-tests", Repeats: RepeatsUndisputed(repeats)}
		}},
		{name: "when ParseFindingOutline with a must finding kept after a dispute marshalled then returns it", first: 1, outline: func(id FindingID, repeats FindingID) FindingOutline {
			return MustOutline{ID: id, Policy: "unit-tests", Repeats: RepeatsDisputed(repeats)}
		}},
		{name: "when ParseFindingOutline with a task finding marshalled then returns it", first: 1, outline: func(id FindingID, _ FindingID) FindingOutline {
			return LesserOutline{ID: id, Severity: "task"}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(id, repeats uint16) bool {
				outline := tt.outline(tt.first+FindingID(id), tt.first+FindingID(repeats))
				content, err := json.Marshal(outline)
				got, parseErr := ParseFindingOutline(content)
				return err == nil && parseErr == nil && reflect.DeepEqual(got, outline)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
