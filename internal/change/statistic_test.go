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
		{name: "when ParseStatistic with a workflow review then returns the workflow review", content: `{"review":"workflow"}`, want: WorkflowReview{}, wantErr: `<nil>`},
		{name: "when ParseStatistic with a review of something else then returns an error naming it", content: `{"review":"product"}`, want: nil, wantErr: `the statistic records the review "product", which is not of the workflow`},
		{name: "when ParseStatistic with content that is not JSON then returns an error", content: `{`, want: nil, wantErr: `the statistic is not one JSON object of measures: unexpected end of JSON input`},
		{name: "when ParseStatistic with a lead time that is not a whole number then returns an error", content: `{"lead-time":1.5}`, want: nil, wantErr: `the statistic is not one JSON object of measures: the lead time is not a whole number of minutes: json: cannot unmarshal number 1.5 into Go value of type int64`},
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
		{name: "when ParseStatistic with a merged change as aoni records it then returns it with its lead time in whole minutes", property: func(merged MergedChange) bool {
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
		{name: "when MarshalJSON with a merged change then returns its measures in the order of the spec with the lead time in whole minutes", statistic: MergedChange{Change: "add-greeting", Creation: "0000 refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD", Measures: Measures{Rounds: 2, MustFindings: 1, FailedRuns: 3, Stuck: 1, Questions: 4, ChangedLines: 100, LeadTime: LeadTime(24*time.Hour + 59*time.Second)}}, want: `{"change":"add-greeting","creation":"0000 refs/heads/add-greeting@{1700000000 +0000} branch: Created from HEAD","rounds":2,"must-findings":1,"failed-runs":3,"stuck":1,"questions":4,"changed-lines":100,"lead-time":1440}`},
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
