//go:build small

package change

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
	"time"
)

func TestParseStatistic(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    Statistic
		wantErr string
	}{
		{name: "when ParseStatistic with the measures of a change then returns the merged change", content: `{"change":"add-greeting","creation":"0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: MergedChange{Change: "add-greeting", Creation: "0000 aoni <aoni@example.com> refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: Measures{Rounds: 2, MustFindings: 1, FailedRuns: 3, Stuck: 1, Questions: 4, ChangedLines: 100, LeadTime: LeadTime(24 * time.Hour)}}, wantErr: `<nil>`},
		{name: "when ParseStatistic with the measures of threads then returns them", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":5,"shift-right-threads":6}`, want: MergedChange{Change: "add-greeting", Creation: "0000", Measures: Measures{Rounds: 2, MustFindings: 1, FailedRuns: 3, Stuck: 1, Questions: 4, ChangedLines: 100, LeadTime: LeadTime(24 * time.Hour), MustThreads: 5, ShiftRightThreads: 6}}, wantErr: `<nil>`},
		{name: "when ParseStatistic with a record written before the threads were measured then returns them as 0", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: MergedChange{Change: "add-greeting", Creation: "0000", Measures: Measures{Rounds: 2, MustFindings: 1, FailedRuns: 3, Stuck: 1, Questions: 4, ChangedLines: 100, LeadTime: LeadTime(24 * time.Hour)}}, wantErr: `<nil>`},
		{name: "when ParseStatistic with a null \"must-threads\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":null}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":null} lacks "must-threads"`},
		{name: "when ParseStatistic with -1 \"shift-right-threads\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"shift-right-threads":-1}`, want: nil, wantErr: `the "shift-right-threads" of the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"shift-right-threads":-1} is broken: the tally -1 is negative`},
		{name: "when ParseStatistic with the listed must threads then returns them", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":1,"listed-must-threads":[{"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g","severity":"must","policy":"tests"},{"answer":"r","choice":"resolve"}]}]}`, want: MergedChange{Change: "add-greeting", Creation: "0000", Measures: Measures{Rounds: 2, MustFindings: 1, FailedRuns: 3, Stuck: 1, Questions: 4, ChangedLines: 100, LeadTime: LeadTime(24 * time.Hour), MustThreads: 1}, Listed: []MustThread{{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: []Turn{ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, Resolve{Answer: "r", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}}, wantErr: `<nil>`},
		{name: "when ParseStatistic with a listed must thread of no policy then returns it with no policy", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":1,"listed-must-threads":[{"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"}]}]}`, want: MergedChange{Change: "add-greeting", Creation: "0000", Measures: Measures{Rounds: 2, MustFindings: 1, FailedRuns: 3, Stuck: 1, Questions: 4, ChangedLines: 100, LeadTime: LeadTime(24 * time.Hour), MustThreads: 1}, Listed: []MustThread{{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: []Turn{ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}}, wantErr: `<nil>`},
		{name: "when ParseStatistic with a listed must thread of a policy beside its entries then returns an error naming the key", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":1,"listed-must-threads":[{"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"}],"policy":"tests"}]}`, want: nil, wantErr: `the "listed-must-threads" of the statistic {`},
		{name: "when ParseStatistic with a listed must thread lacking its entries then returns an error naming the key", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":1,"listed-must-threads":[{"at":{"file":"f","side":"new","start":1,"end":1}}]}`, want: nil, wantErr: `the "listed-must-threads" of the statistic {`},
		{name: "when ParseStatistic with a listed must thread of an entry that is not one then returns an error naming the key", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":1,"listed-must-threads":[{"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"choice":"resolve"}]}]}`, want: nil, wantErr: `the "listed-must-threads" of the statistic {`},
		{name: "when ParseStatistic with listed must threads that are not a list then returns an error naming the key", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":1,"listed-must-threads":{"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g","severity":"must","policy":"tests"},{"answer":"r","choice":"resolve"}]}}`, want: nil, wantErr: `the "listed-must-threads" of the statistic {`},
		{name: "when ParseStatistic with the tokens of the change then returns them", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"tokens":{"input":1,"cache-creation":2,"cache-read":3,"output":4}}`, want: MergedChange{Change: "add-greeting", Creation: "0000", Measures: Measures{Rounds: 2, MustFindings: 1, FailedRuns: 3, Stuck: 1, Questions: 4, ChangedLines: 100, LeadTime: LeadTime(24 * time.Hour)}, Tokens: &Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}, wantErr: `<nil>`},
		{name: "when ParseStatistic with null \"tokens\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"tokens":null}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"tokens":null} lacks "tokens"`},
		{name: "when ParseStatistic with negative \"tokens\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"tokens":{"output":-1}}`, want: nil, wantErr: `the "tokens" of the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"tokens":{"output":-1}} is broken: the tally -1 is negative`},
		{name: "when ParseStatistic with a workflow review then returns the workflow review", content: `{"review":"workflow"}`, want: WorkflowReview{}, wantErr: `<nil>`},
		{name: "when ParseStatistic with a review of something else then returns an error naming it", content: `{"review":"product"}`, want: nil, wantErr: `the statistic records the review "product", which is not of the workflow`},
		{name: "when ParseStatistic with content that is not JSON then returns an error", content: `{`, want: nil, wantErr: `the statistic is not one JSON object of measures: unexpected end of JSON input`},
		{name: "when ParseStatistic with JSON null then returns an error", content: `null`, want: nil, wantErr: `the statistic is not one JSON object of measures: null`},
		{name: "when ParseStatistic with a review that is not a string then returns an error naming the record", content: `{"review":1}`, want: nil, wantErr: `the review of the statistic {"review":1} is not a string: json: cannot unmarshal number into Go value of type string`},
		{name: "when ParseStatistic with a record lacking \"change\" then returns an error naming the key and the record", content: `{"creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the statistic {"creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} lacks "change"`},
		{name: "when ParseStatistic with a record lacking \"creation\" then returns an error naming the key and the record", content: `{"change":"add-greeting","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the statistic {"change":"add-greeting","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} lacks "creation"`},
		{name: "when ParseStatistic with a record lacking \"rounds\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} lacks "rounds"`},
		{name: "when ParseStatistic with a record lacking \"must-findings\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","rounds":2,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} lacks "must-findings"`},
		{name: "when ParseStatistic with a record lacking \"failed-runs\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} lacks "failed-runs"`},
		{name: "when ParseStatistic with a record lacking \"stuck\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"questions":4,"changed-lines":100,"lead-time":1440} lacks "stuck"`},
		{name: "when ParseStatistic with a record lacking \"questions\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"changed-lines":100,"lead-time":1440} lacks "questions"`},
		{name: "when ParseStatistic with a record lacking \"changed-lines\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"lead-time":1440}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"lead-time":1440} lacks "changed-lines"`},
		{name: "when ParseStatistic with a record lacking \"lead-time\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100}`, want: nil, wantErr: `the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100} lacks "lead-time"`},
		{name: "when ParseStatistic with a null \"change\" then returns an error naming the key and the record", content: `{"change":null,"creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the statistic {"change":null,"creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} lacks "change"`},
		{name: "when ParseStatistic with a \"change\" that is not a string then returns an error naming the key and the record", content: `{"change":1,"creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the "change" of the statistic {"change":1,"creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} is broken: json: cannot unmarshal number into Go value of type string`},
		{name: "when ParseStatistic with -1 \"rounds\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":-1,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the "rounds" of the statistic {"change":"add-greeting","creation":"0000","rounds":-1,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} is broken: the tally -1 is negative`},
		{name: "when ParseStatistic with 1.5 \"rounds\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":1.5,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the "rounds" of the statistic {"change":"add-greeting","creation":"0000","rounds":1.5,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} is broken: the tally is not a whole number: json: cannot unmarshal number 1.5 into Go value of type int`},
		{name: "when ParseStatistic with a string \"rounds\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":"2","must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`, want: nil, wantErr: `the "rounds" of the statistic {"change":"add-greeting","creation":"0000","rounds":"2","must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440} is broken: the tally is not a whole number: json: cannot unmarshal string into Go value of type int`},
		{name: "when ParseStatistic with -1 \"changed-lines\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":-1,"lead-time":1440}`, want: nil, wantErr: `the "changed-lines" of the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":-1,"lead-time":1440} is broken: the tally -1 is negative`},
		{name: "when ParseStatistic with -1 \"lead-time\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":-1}`, want: nil, wantErr: `the "lead-time" of the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":-1} is broken: the lead time of -1 minutes is negative`},
		{name: "when ParseStatistic with 1.5 \"lead-time\" then returns an error naming the key and the record", content: `{"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1.5}`, want: nil, wantErr: `the "lead-time" of the statistic {"change":"add-greeting","creation":"0000","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1.5} is broken: the lead time is not a whole number of minutes: json: cannot unmarshal number 1.5 into Go value of type int64`},
		{name: "when ParseStatistic with 0 for every measure then returns the merged change", content: `{"change":"add-greeting","creation":"0000","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":0,"lead-time":0}`, want: MergedChange{Change: "add-greeting", Creation: "0000"}, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseStatistic([]byte(tt.content))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseStatisticProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseStatistic with a merged change as aoni records it then returns it with its lead time in whole minutes", property: func(change string, creation string, rounds uint32, musts uint32, failed uint32, stuck uint32, questions uint32, lines uint32, lead uint32) bool {
			merged := MergedChange{Change: change, Creation: creation, Measures: Measures{Rounds: Tally(rounds), MustFindings: Tally(musts), FailedRuns: Tally(failed), Stuck: Tally(stuck), Questions: Tally(questions), ChangedLines: Tally(lines), LeadTime: LeadTime(lead)}}
			content, err := json.Marshal(merged)
			got, parseErr := ParseStatistic(content)
			merged.LeadTime = merged.LeadTime / LeadTime(time.Minute) * LeadTime(time.Minute)
			return err == nil && parseErr == nil && reflect.DeepEqual(got, merged)
		}},
		{name: "when ParseStatistic with a workflow review as aoni records it then returns the workflow review", property: func(review WorkflowReview) bool {
			content, err := json.Marshal(review)
			got, parseErr := ParseStatistic(content)
			return err == nil && parseErr == nil && got == WorkflowReview{}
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

func TestMarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		statistic Statistic
		want      string
	}{
		{name: "when MarshalJSON with a merged change then returns its measures in the order of the spec with the lead time in whole minutes", statistic: MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: Measures{Rounds: 2, MustFindings: 1, FailedRuns: 3, Stuck: 1, Questions: 4, ChangedLines: 100, LeadTime: LeadTime(24*time.Hour + 59*time.Second), MustThreads: 5, ShiftRightThreads: 6}}, want: `{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440,"must-threads":5,"shift-right-threads":6}`},
		{name: "when MarshalJSON with a merged change of a must thread then returns the thread after the measures", statistic: MergedChange{Change: "add-greeting", Creation: "0000", Measures: Measures{MustThreads: 1}, Listed: []MustThread{{At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: []Turn{ThreadAnswer{Answer: "a", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NamedPolicy{Name: "tests"}}, ShiftRight: Unmarked{}}}, Resolve{Answer: "r", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}}, want: `{"change":"add-greeting","creation":"0000","rounds":0,"must-findings":0,"failed-runs":0,"stuck":0,"questions":0,"changed-lines":0,"lead-time":0,"must-threads":1,"shift-right-threads":0,"listed-must-threads":[{"at":{"file":"f","side":"new","start":1,"end":1},"entries":[{"answer":"a"},{"stance":"agree","grounds":"g","severity":"must","policy":"tests"},{"answer":"r","choice":"resolve"}]}]}`},
		{name: "when MarshalJSON with a workflow review then returns the review of the workflow", statistic: WorkflowReview{}, want: `{"review":"workflow"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.statistic)

			if string(got) != tt.want || err != nil {
				t.Errorf("got %s, %v, want %s", got, err, tt.want)
			}
		})
	}
}
