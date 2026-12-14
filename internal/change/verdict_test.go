//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestResolveProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Resolve with Unsettled and an id among its findings then returns where the resolution is recorded", property: func(review uint16, next uint16, id uint8) bool {
			listed := make([]Listed, int(id)+1)
			gotReview, gotNext, err := Unsettled{Review: ReviewIndex(review), Next: ResolutionIndex(next), Listed: listed}.Resolve(Resolution{ID: FindingID(id) + 1, Settlement: Accepted{}})
			return err == nil && gotReview == ReviewIndex(review) && gotNext == ResolutionIndex(next)
		}},
		{name: "when Resolve with Unsettled and an id past its findings then returns an error naming both", property: func(findings uint8, past uint8) bool {
			id := FindingID(findings) + FindingID(past) + 1
			_, _, err := Unsettled{Listed: make([]Listed, int(findings))}.Resolve(Resolution{ID: id, Settlement: Declined{}})
			return fmt.Sprint(err) == fmt.Sprintf("the latest review holds %d findings, so the id %d names none of them", findings, id)
		}},
		{name: "when Resolve with Unreviewed then returns an error naming the id", property: func(id uint16) bool {
			_, _, err := Unreviewed{}.Resolve(Resolution{ID: FindingID(id) + 1, Settlement: Accepted{}})
			return fmt.Sprint(err) == fmt.Sprintf("no review of this round has recorded findings, so the id %d names no finding", int(id)+1)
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

func TestFindings(t *testing.T) {
	tests := []struct {
		name     string
		awaiting Awaiting
		want     []Listed
	}{
		{name: "when Findings with Unreviewed then returns no findings", awaiting: Unreviewed{}, want: []Listed{}},
		{name: "when Findings with Unsettled then returns its listed findings", awaiting: Unsettled{Listed: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}}, want: []Listed{{ID: 1, Finding: Nit{Fix: "f"}, Standing: Unresolved{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.awaiting.Findings()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
