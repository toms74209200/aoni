//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestHistoryPlaced(t *testing.T) {
	tests := []struct {
		name    string
		history History
		want    []PlacedRecord
	}{
		{name: "when Placed with records of two kinds then returns each with the time it comes by and its place counted from 1", history: History{Records: []Record{
			{ID: "B2", Change: ToldChange{Branch: "a", ID: "B2"}, What: CheckRun{Started: 2, Check: "<", Transition: "edit", End: ShellExited{Code: 1}, DurationMS: 3}},
			{ID: "A1", Change: ToldChange{Branch: "a", ID: "B2"}, What: StateEntry{State: "Editing", Seen: 1, Entered: EnteredAt(0)}},
		}}, want: []PlacedRecord{
			{At: 2, Seq: 1, ID: "B2", Record: []byte(`{"id":"B2","type":"check-run","change":{"branch":"a","id":"B2"},"started-at":"1970-01-01T00:00:00.002Z","check":"\u003c","transition":"edit","outcome":{"exit":1},"duration-ms":3}`)},
			{At: 1, Seq: 2, ID: "A1", Record: []byte(`{"id":"A1","type":"state-entry","change":{"branch":"a","id":"B2"},"seen-at":"1970-01-01T00:00:00.001Z","state":"Editing","entered-at":"1970-01-01T00:00:00.000Z"}`)},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []PlacedRecord{}
			for placed, err := range tt.history.Placed() {
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, placed)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
