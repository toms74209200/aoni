//go:build small

package change

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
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

func TestParsePlacedRecord(t *testing.T) {
	tests := []struct {
		name string
		line string
		want PlacedRecord
	}{
		{name: "when ParsePlacedRecord with a record then returns it as it came at its time and its place", line: `{"at":"2026-12-29T01:02:03.004Z","seq":10,"record":{ "wind":{"knots":1.50},"id":"A","type":"weather-report"}}`, want: PlacedRecord{At: 1798506123004, Seq: 10, ID: "A", Record: []byte(`{ "wind":{"knots":1.50},"id":"A","type":"weather-report"}`)}},
		{name: "when ParsePlacedRecord with fields it does not know then returns the record", line: `{"by":1,"record":{"type":"","id":""},"seq":1,"at":"1970-01-01T00:00:00.000Z"}`, want: PlacedRecord{Seq: 1, Record: []byte(`{"type":"","id":""}`)}},
		{name: "when ParsePlacedRecord with a field told twice in the record then returns the record as it came", line: `{"at":"1970-01-01T00:00:00.000Z","seq":1,"record":{"id":"A","type":"t","x":1,"x":2}}`, want: PlacedRecord{Seq: 1, ID: "A", Record: []byte(`{"id":"A","type":"t","x":1,"x":2}`)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePlacedRecord([]byte(tt.line))
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, %v, want %+v", got, err, tt.want)
			}
		})
	}
}

func TestParsePlacedRecordWithNoRecord(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{name: "when ParsePlacedRecord with nothing then returns an error", line: ``},
		{name: "when ParsePlacedRecord with half an object then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"rec`},
		{name: "when ParsePlacedRecord with two objects then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":"B","type":"t"}} {}`},
		{name: "when ParsePlacedRecord with null then returns an error", line: `null`},
		{name: "when ParsePlacedRecord with no time then returns an error", line: `{"seq":2,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with a time that is a number then returns an error", line: `{"at":1,"seq":2,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with a time that is no time then returns an error", line: `{"at":"yesterday","seq":2,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with a time in microseconds then returns an error", line: `{"at":"2026-12-29T01:02:03.005000Z","seq":2,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with a time of another zone then returns an error", line: `{"at":"2026-12-29T01:02:03.005+09:00","seq":2,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with the name of a field in capitals then returns an error", line: `{"AT":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with no place then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with the place 0 then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":0,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with a place before 0 then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":-1,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with a place between two then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2.5,"record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with a place that is a string then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":"2","record":{"id":"B","type":"t"}}`},
		{name: "when ParsePlacedRecord with no record then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2}`},
		{name: "when ParsePlacedRecord with a record that is null then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":null}`},
		{name: "when ParsePlacedRecord with a record that is a string then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":"B"}`},
		{name: "when ParsePlacedRecord with a record of no id then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"type":"t"}}`},
		{name: "when ParsePlacedRecord with a record whose id is null then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":null,"type":"t"}}`},
		{name: "when ParsePlacedRecord with a record whose id is a number then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":7,"type":"t"}}`},
		{name: "when ParsePlacedRecord with a record of no type then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":"B"}}`},
		{name: "when ParsePlacedRecord with a record whose type is a list then returns an error", line: `{"at":"2026-12-29T01:02:03.005Z","seq":2,"record":{"id":"B","type":["t"]}}`},
		{name: "when ParsePlacedRecord with bytes that are no UTF-8 then returns an error", line: "{\"at\":\"2026-12-29T01:02:03.005Z\",\"seq\":2,\"record\":{\"id\":\"B\",\"type\":\"\xff\"}}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePlacedRecord([]byte(tt.line))
			if err == nil || !reflect.DeepEqual(got, PlacedRecord{}) {
				t.Errorf("got %+v, %v, want an error alone", got, err)
			}
		})
	}
}

func TestParsePlacedRecordLaws(t *testing.T) {
	tests := []struct {
		name string
		kind Kind
	}{
		{name: "when ParsePlacedRecord with a record as Placed told it then returns the same", kind: "check-run"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(id string, branch string, at uint32, check string) bool {
				history := History{Records: []Record{{ID: EventID(id), Change: ToldChange{Branch: branch, ID: EventID(id)}, What: CheckRun{Started: Instant(at), Check: check, End: ShellExited{}}}}}
				for placed, err := range history.Placed() {
					line, tellErr := json.Marshal(placed)
					got, parseErr := ParsePlacedRecord(line)
					if errors.Join(err, tellErr, parseErr) != nil || !reflect.DeepEqual(got, placed) || !strings.Contains(string(got.Record), string(tt.kind)) {
						return false
					}
				}
				return true
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
