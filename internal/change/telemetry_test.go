//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseTelemetry(t *testing.T) {
	tests := []struct {
		name        string
		recorded    Count
		statistics  []LedgerRead
		branch      string
		created     Known
		want        Telemetry
		wantHistory []Statistic
		wantErr     string
	}{
		{name: "when ParseTelemetry with no statistic then returns the change unmeasured with no history", recorded: Counted{}, statistics: []LedgerRead{}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Unmeasured{Records: Records{}}, wantHistory: []Statistic{}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with other changes and a workflow review then returns the change unmeasured with them in the history in order", recorded: Counted{Entries: 3}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"merged-1","creation":"1111 refs/heads/merged-1@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)},
			Present{Content: []byte(`{"review":"workflow"}`)},
			Present{Content: []byte(`{"change":"merged-2","creation":"2222 refs/heads/merged-2@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Unmeasured{Records: Records(`{"change":"merged-1","creation":"1111 refs/heads/merged-1@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}` + "\n" + `{"change":"merged-2","creation":"2222 refs/heads/merged-2@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}` + "\n")}, wantHistory: []Statistic{MergedChange{Change: "merged-1", Creation: "1111 refs/heads/merged-1@{1700000000 +0000}", Measures: Measures{ChangedLines: 1}}, WorkflowReview{Of: UnnamedChange{}}, MergedChange{Change: "merged-2", Creation: "2222 refs/heads/merged-2@{1700000000 +0000}", Measures: Measures{ChangedLines: 2}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with an earlier branch of the name of the change then returns the change unmeasured with it in the history", recorded: Counted{Entries: 1}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1600000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Unmeasured{Records: Records(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1600000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}` + "\n")}, wantHistory: []Statistic{MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1600000000 +0000}", Measures: Measures{ChangedLines: 1}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with the measures of the change then returns it measured with the changes before it earlier and the records up to it one a line", recorded: Counted{Entries: 3}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"merged-1","creation":"1111 refs/heads/merged-1@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)},
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}` + "\n")},
			Present{Content: []byte(`{"change":"merged-2","creation":"2222 refs/heads/merged-2@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Measured{Measures: Measures{ChangedLines: 100}, Earlier: []Statistic{MergedChange{Change: "merged-1", Creation: "1111 refs/heads/merged-1@{1700000000 +0000}", Measures: Measures{ChangedLines: 1}}}, Records: Records(`{"change":"merged-1","creation":"1111 refs/heads/merged-1@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}` + "\n" + `{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}` + "\n")}, wantHistory: []Statistic{MergedChange{Change: "merged-1", Creation: "1111 refs/heads/merged-1@{1700000000 +0000}", Measures: Measures{ChangedLines: 1}}, MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100}}, MergedChange{Change: "merged-2", Creation: "2222 refs/heads/merged-2@{1700000000 +0000}", Measures: Measures{ChangedLines: 2}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with a workflow review before the measures of the change then returns it measured with the review earlier", recorded: Counted{Entries: 2}, statistics: []LedgerRead{
			Present{Content: []byte(`{"review":"workflow"}`)},
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Measured{Measures: Measures{ChangedLines: 100}, Earlier: []Statistic{WorkflowReview{Of: UnnamedChange{}}}, Records: Records(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}` + "\n")}, wantHistory: []Statistic{WorkflowReview{Of: UnnamedChange{}}, MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with the measures of the change and its must threads then returns it measured with its must threads", recorded: Counted{Entries: 1}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0,"must-threads":1,"listed-must-threads":[{"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g","severity":"must","policy":"tests"},{"answer":"r","choice":"resolve"}]}]}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Measured{Measures: Measures{ChangedLines: 100, MustThreads: 1}, Listed: []MustThread{{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: []Turn{ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, Resolve{Answer: "r", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}, Earlier: []Statistic{}, Records: Records(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0,"must-threads":1,"listed-must-threads":[{"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g","severity":"must","policy":"tests"},{"answer":"r","choice":"resolve"}]}]}` + "\n")}, wantHistory: []Statistic{MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100, MustThreads: 1}, Listed: []MustThread{{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: []Turn{ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, Resolve{Answer: "r", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with a workflow review after the measures of the change then returns it reviewed", recorded: Counted{Entries: 2}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)},
			Present{Content: []byte(`{"review":"workflow"}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Reviewed{}, wantHistory: []Statistic{MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100}}, WorkflowReview{Of: UnnamedChange{}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with another change and a workflow review naming no change after the measures of the change then returns it measured", recorded: Counted{Entries: 4}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)},
			Present{Content: []byte(`{"change":"merged-1","creation":"1111 refs/heads/merged-1@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)},
			Present{Content: []byte(`{"review":"workflow"}`)},
			Present{Content: []byte(`{"change":"merged-2","creation":"2222 refs/heads/merged-2@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":2,"lead-time":0}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Measured{Measures: Measures{ChangedLines: 100}, Earlier: []Statistic{}, Records: Records(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}` + "\n")}, wantHistory: []Statistic{MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100}}, MergedChange{Change: "merged-1", Creation: "1111 refs/heads/merged-1@{1700000000 +0000}", Measures: Measures{ChangedLines: 1}}, WorkflowReview{Of: UnnamedChange{}}, MergedChange{Change: "merged-2", Creation: "2222 refs/heads/merged-2@{1700000000 +0000}", Measures: Measures{ChangedLines: 2}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with a workflow review naming the change after the measures of another change then returns it reviewed", recorded: Counted{Entries: 3}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)},
			Present{Content: []byte(`{"change":"merged-1","creation":"1111 refs/heads/merged-1@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)},
			Present{Content: []byte(`{"review":"workflow","change":"add-greeting"}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Reviewed{}, wantHistory: []Statistic{MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100}}, MergedChange{Change: "merged-1", Creation: "1111 refs/heads/merged-1@{1700000000 +0000}", Measures: Measures{ChangedLines: 1}}, WorkflowReview{Of: NamedChange{Change: "add-greeting"}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with a workflow review naming another change after the measures of the change then returns it measured", recorded: Counted{Entries: 3}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"merged-1","creation":"1111 refs/heads/merged-1@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}`)},
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)},
			Present{Content: []byte(`{"review":"workflow","change":"merged-1"}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Measured{Measures: Measures{ChangedLines: 100}, Earlier: []Statistic{MergedChange{Change: "merged-1", Creation: "1111 refs/heads/merged-1@{1700000000 +0000}", Measures: Measures{ChangedLines: 1}}}, Records: Records(`{"change":"merged-1","creation":"1111 refs/heads/merged-1@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":1,"lead-time":0}` + "\n" + `{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}` + "\n")}, wantHistory: []Statistic{MergedChange{Change: "merged-1", Creation: "1111 refs/heads/merged-1@{1700000000 +0000}", Measures: Measures{ChangedLines: 1}}, MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100}}, WorkflowReview{Of: NamedChange{Change: "merged-1"}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with the direction of a human before the measures of the change then returns it measured with the direction earlier", recorded: Counted{Entries: 2}, statistics: []LedgerRead{
			Present{Content: []byte(`{"direction":{"answer":"a"}}`)},
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Measured{Measures: Measures{ChangedLines: 100}, Earlier: []Statistic{HumanDirection{Direction: Answer{Answer: "a"}}}, Records: Records(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}` + "\n")}, wantHistory: []Statistic{HumanDirection{Direction: Answer{Answer: "a"}}, MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with the direction of a human after the measures of the change then returns it measured with the direction next", recorded: Counted{Entries: 2}, statistics: []LedgerRead{
			Present{Content: []byte(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}`)},
			Present{Content: []byte(`{"direction":{"answer":"a"}}`)},
		}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: Measured{Measures: Measures{ChangedLines: 100}, Earlier: []Statistic{}, Records: Records(`{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000}","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":100,"lead-time":0}` + "\n")}, wantHistory: []Statistic{MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000}", Measures: Measures{ChangedLines: 100}}, HumanDirection{Direction: Answer{Answer: "a"}}}, wantErr: `<nil>`},
		{name: "when ParseTelemetry with statistics that cannot be counted then returns the error", recorded: Uncountable{Err: errors.New("permission denied")}, statistics: []LedgerRead{}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: nil, wantHistory: nil, wantErr: `cannot count the statistics in the ledger: permission denied`},
		{name: "when ParseTelemetry with a statistic counted but absent then returns the ledger broken", recorded: Counted{Entries: 1}, statistics: []LedgerRead{Absent{}}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: nil, wantHistory: nil, wantErr: `the ledger is broken: it holds no statistic 0`},
		{name: "when ParseTelemetry with a statistic that cannot be read then returns the error", recorded: Counted{Entries: 1}, statistics: []LedgerRead{Unreadable{Err: errors.New("permission denied")}}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: nil, wantHistory: nil, wantErr: `cannot read the statistic 0 in the ledger: permission denied`},
		{name: "when ParseTelemetry with a statistic that was not read then returns an error", recorded: Counted{Entries: 1}, statistics: []LedgerRead{nil}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: nil, wantHistory: nil, wantErr: `the statistic 0 in the ledger was not read: <nil>`},
		{name: "when ParseTelemetry with a statistic that is not JSON then returns the ledger broken", recorded: Counted{Entries: 1}, statistics: []LedgerRead{Present{Content: []byte(`{`)}}, branch: "add-greeting", created: Known{Entry: "0000 refs/heads/add-greeting@{1700000000 +0000}"}, want: nil, wantHistory: nil, wantErr: `the ledger is broken: the statistic 0: the statistic is not one JSON object of measures: unexpected end of JSON input`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, history, err := ParseTelemetry(tt.recorded, func(index StatisticIndex) LedgerRead {
				return tt.statistics[index]
			}, tt.branch, tt.created)

			if !reflect.DeepEqual(got, tt.want) || !reflect.DeepEqual(history, tt.wantHistory) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %#v, %#v, %v, want %#v, %#v, %v", got, history, err, tt.want, tt.wantHistory, tt.wantErr)
			}
		})
	}
}

func TestParseTelemetryProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseTelemetry with other changes only then returns the change unmeasured with all of them in the history in order", property: func(lines []uint16, branch string, entry string) bool {
			statistics := make([]LedgerRead, 0, len(lines))
			earlier := make([]Statistic, 0, len(lines))
			records := Records{}
			for i, changed := range lines {
				statistics = append(statistics, Present{Content: fmt.Appendf(nil, `{"change":"merged-%d","creation":"%d","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":%d,"lead-time":0}`, i, i, changed)})
				earlier = append(earlier, MergedChange{Change: fmt.Sprintf("merged-%d", i), Creation: fmt.Sprint(i), Measures: Measures{ChangedLines: Tally(changed)}})
				records = fmt.Appendf(records, `{"change":"merged-%d","creation":"%d","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":%d,"lead-time":0}`+"\n", i, i, changed)
			}
			got, history, err := ParseTelemetry(Counted{Entries: len(lines)}, func(index StatisticIndex) LedgerRead {
				return statistics[index]
			}, "add-greeting"+branch, Known{Entry: "~" + entry})
			return err == nil && reflect.DeepEqual(got, Unmeasured{Records: records}) && reflect.DeepEqual(history, earlier)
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
