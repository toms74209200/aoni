//go:build small

package change

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseReviewProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseReview with a nit finding of any fix then returns it", property: func(fix string, first rune) bool {
			want := Review{Findings: []Finding{Nit{Fix: Word("w" + string(first) + fix)}}}
			input, err := json.Marshal(map[string][]map[string]string{"findings": {{"severity": "nit", "fix": "w" + string(first) + fix}}})
			if err != nil {
				return false
			}
			gathering, err := ParseReview(input, FirstRound{})
			got, judged := gathering.Judged(Violations{})
			return err == nil && judged == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseReview with a must finding at any line of a file then returns it", property: func(file string, first rune, line uint16) bool {
			want := Review{Findings: []Finding{Must{Policy: "p", At: []Place{FileLine{File: string(first) + file, Line: int(line) + 1, Side: NewSide{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}
			input, err := json.Marshal(map[string][]map[string]any{"findings": {{"severity": "must", "policy": "p", "at": []map[string]any{{"file": string(first) + file, "line": int(line) + 1}}, "evidence": "e", "fix": "f"}}})
			if err != nil {
				return false
			}
			gathering, err := ParseReview(input, FirstRound{})
			got, judged := gathering.Judged(Violations{})
			return err == nil && judged == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseReview with a must finding at any line of a commit message then returns it", property: func(id [20]byte, line uint16) bool {
			sha := hex.EncodeToString(id[:])
			want := Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: Sha(sha), Part: BodyLine{Line: int(line) + 1}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}
			input, err := json.Marshal(map[string][]map[string]any{"findings": {{"severity": "must", "policy": "p", "at": []map[string]any{{"commit": sha, "body-line": int(line) + 1}}, "evidence": "e", "fix": "f"}}})
			if err != nil {
				return false
			}
			gathering, err := ParseReview(input, FirstRound{})
			got, judged := gathering.Judged(Violations{})
			return err == nil && judged == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseReview with a nit finding holding a key of no severity then returns an error naming its path", property: func(first rune, rest string) bool {
			key := "x" + string(first) + rest
			input, err := json.Marshal(map[string][]map[string]string{"findings": {{"severity": "nit", "fix": "f", key: "v"}}})
			if err != nil {
				return false
			}
			gathering, err := ParseReview(input, FirstRound{})
			_, judged := gathering.Judged(Violations{})
			return err == nil && fmt.Sprint(judged) == fmt.Sprintf("findings[0].%s is not a field of a nit finding", key)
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

func TestParseReview(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		latest  Latest
		want    Review
		wantErr string
	}{
		{name: "when ParseReview with no findings then returns an empty review", input: `{"findings": []}`, want: Review{Findings: []Finding{}}, wantErr: `<nil>`},
		{name: "when ParseReview with a finding of every severity then returns them in order", input: `{"findings": [
			{"severity": "must", "policy": "functions", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"},
			{"severity": "task", "title": "t", "cases": ["c", "d"]},
			{"severity": "imo", "alternative": "a", "tradeoff": "t"},
			{"severity": "nit", "fix": "f"}]}`, want: Review{Findings: []Finding{
			Must{Policy: "functions", At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}},
			Task{Title: "t", Cases: []Word{"c", "d"}},
			Imo{Alternative: "a", Tradeoff: "t"},
			Nit{Fix: "f"},
		}}, wantErr: `<nil>`},
		{name: "when ParseReview with a must finding at every kind of place then returns the places", input: `{"findings": [{"severity": "must", "policy": "p", "at": [
			{"file": "a.go", "line": 2},
			{"file": "a.go", "line": 3, "side": "old"},
			{"commit": "abcdef0"},
			{"commit": "abcdef0", "body-line": 4}], "evidence": "e", "fix": "f"}]}`, want: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{
				FileLine{File: "a.go", Line: 2, Side: NewSide{}},
				FileLine{File: "a.go", Line: 3, Side: OldSide{}},
				Commit{Sha: "abcdef0", Part: WholeCommit{}},
				Commit{Sha: "abcdef0", Part: BodyLine{Line: 4}},
			}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}},
		}}, wantErr: `<nil>`},
		{name: "when ParseReview with a must finding caused by places then returns them", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "caused_by": [{"file": "b.go", "line": 5, "side": "old"}]}]}`, want: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", CausedBy: []Place{FileLine{File: "b.go", Line: 5, Side: OldSide{}}}, Repeats: RepeatsNothing{}},
		}}, wantErr: `<nil>`},
		{name: "when ParseReview with no input then returns an error", input: ``, wantErr: `the review is not one JSON object: `},
		{name: "when ParseReview with input that is not JSON then returns an error", input: `findings: []`, wantErr: `the review is not one JSON object: `},
		{name: "when ParseReview with a JSON array then returns an error", input: `[{"findings": []}]`, wantErr: `the review is not one JSON object: `},
		{name: "when ParseReview with JSON null then returns an error", input: `null`, wantErr: `the review is not one JSON object: null`},
		{name: "when ParseReview with an empty object then returns an error naming the findings", input: `{}`, wantErr: `the review lacks "findings"`},
		{name: "when ParseReview with a key besides the findings then returns an error naming it", input: `{"findings": [], "verdict": "ok"}`, wantErr: `verdict is not a field of the review`},
		{name: "when ParseReview with findings in an object then returns an error naming the findings", input: `{"findings": {"severity": "nit", "fix": "f"}}`, wantErr: `findings is not a JSON list: `},
		{name: "when ParseReview with null findings then returns an error naming the findings", input: `{"findings": null}`, wantErr: `findings is not a JSON list: null`},
		{name: "when ParseReview with a finding that is a string then returns an error naming its path", input: `{"findings": ["f"]}`, wantErr: `findings[0] is not one JSON object: `},
		{name: "when ParseReview with a null finding then returns an error naming its path", input: `{"findings": [{"severity": "nit", "fix": "f"}, null]}`, wantErr: `findings[1] is not one JSON object: null`},
		{name: "when ParseReview with a finding without a severity then returns an error naming it", input: `{"findings": [{"fix": "f"}]}`, wantErr: `findings[0] lacks "severity"`},
		{name: "when ParseReview with a severity that is a number then returns an error naming it", input: `{"findings": [{"severity": 1, "fix": "f"}]}`, wantErr: `findings[0].severity is of the wrong type: `},
		{name: "when ParseReview with an unknown severity then returns an error naming it", input: `{"findings": [{"severity": "should", "fix": "f"}]}`, wantErr: `findings[0].severity "should" is none of must, task, imo and nit`},
		{name: "when ParseReview with a must finding without a policy then returns an error naming it", input: `{"findings": [{"severity": "must", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0] lacks "policy"`},
		{name: "when ParseReview with a must finding with an empty evidence then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "", "fix": "f"}]}`, wantErr: `findings[0].evidence is empty, null or only white space`},
		{name: "when ParseReview with a must finding with a policy of only white space then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": " \t\n  　", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].policy is empty, null or only white space`},
		{name: "when ParseReview with a must finding with a fix of the wrong type then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": 1}]}`, wantErr: `findings[0].fix is of the wrong type: `},
		{name: "when ParseReview with a must finding at no place then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at holds no place`},
		{name: "when ParseReview with a must finding with a title then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "title": "t"}]}`, wantErr: `findings[0].title is not a field of a must finding`},
		{name: "when ParseReview with a must finding at an empty object then returns an error naming the place", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0] lacks "file"`},
		{name: "when ParseReview with a must finding at a file without a line then returns an error naming the place", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0] lacks "line"`},
		{name: "when ParseReview with a must finding at a line that is not a number then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": "1"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].line is of the wrong type: `},
		{name: "when ParseReview with a must finding at line zero then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 0}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].line is 0, not a line number from 1`},
		{name: "when ParseReview with a must finding at a line on an unknown side then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1, "side": "left"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].side "left" is not "old", the side of a removed line`},
		{name: "when ParseReview with a must finding at a line on a side that is a number then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1, "side": 1}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].side is of the wrong type: `},
		{name: "when ParseReview with a must finding at a line with a commit then returns an error naming the line", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1, "commit": "abcdef0"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].file is not a field of a commit`},
		{name: "when ParseReview with a must finding at a commit with a side then returns an error naming the side", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0", "side": "old"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].side is not a field of a commit`},
		{name: "when ParseReview with a must finding at a line of a commit message that is not a number then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0", "body-line": "1"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].body-line is of the wrong type: `},
		{name: "when ParseReview with a must finding at an empty commit then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": ""}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].commit is empty or null`},
		{name: "when ParseReview with a must finding at a commit in capitals then returns it lowered", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "ABCDEF0"}], "evidence": "e", "fix": "f"}]}`, want: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, wantErr: `<nil>`},
		{name: "when ParseReview with a must finding at a commit of 6 hex digits then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].commit: "abcdef" is not a sha of 7 or more hex digits`},
		{name: "when ParseReview with a must finding at a commit that is a number then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": 1234567}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].commit is of the wrong type: `},
		{name: "when ParseReview with a must finding caused by a commit of a character past f then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f", "caused_by": [{"commit": "g1b2c3d"}]}]}`, wantErr: `findings[0].caused_by[0].commit: "g1b2c3d" is not a sha of 7 or more hex digits`},
		{name: "when ParseReview with a must finding at a string then returns an error naming the place", input: `{"findings": [{"severity": "must", "policy": "p", "at": ["a.go:1"], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0] is not one JSON object: `},
		{name: "when ParseReview with a must finding at a null place then returns an error naming the place", input: `{"findings": [{"severity": "must", "policy": "p", "at": [null], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0] is not one JSON object: null`},
		{name: "when ParseReview with a must finding at a place outside a list then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": {"commit": "abcdef0"}, "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at is not a JSON list: `},
		{name: "when ParseReview with a must finding at null then returns an error naming the places", input: `{"findings": [{"severity": "must", "policy": "p", "at": null, "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at is not a JSON list: null`},
		{name: "when ParseReview with a must finding caused by no place then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "caused_by": []}]}`, wantErr: `findings[0].caused_by holds no place`},
		{name: "when ParseReview with a must finding caused by a line on an unknown side then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "caused_by": [{"commit": "abcdef0"}, {"file": "a.go", "line": 1, "side": "left"}]}]}`, wantErr: `findings[0].caused_by[1].side "left" is not "old", the side of a removed line`},
		{name: "when ParseReview with a task finding caused by a line then returns an error naming it", input: `{"findings": [{"severity": "task", "title": "t", "cases": ["c"], "caused_by": [{"file": "a.go", "line": 1}]}]}`, wantErr: `findings[0].caused_by is not a field of a task finding`},
		{name: "when ParseReview with a task finding without cases then returns an error naming them", input: `{"findings": [{"severity": "task", "title": "t"}]}`, wantErr: `findings[0] lacks "cases"`},
		{name: "when ParseReview with a task finding with no case then returns an error naming the cases", input: `{"findings": [{"severity": "task", "title": "t", "cases": []}]}`, wantErr: `findings[0].cases holds no item`},
		{name: "when ParseReview with a task finding with null cases then returns an error naming the cases", input: `{"findings": [{"severity": "task", "title": "t", "cases": null}]}`, wantErr: `findings[0].cases is not a JSON list: null`},
		{name: "when ParseReview with a task finding with an empty case then returns an error naming the cases", input: `{"findings": [{"severity": "task", "title": "t", "cases": ["c", ""]}]}`, wantErr: `findings[0].cases[1] is empty, null or only white space`},
		{name: "when ParseReview with a task finding with a case of only white space then returns an error naming the cases", input: `{"findings": [{"severity": "task", "title": "t", "cases": [" \t\n  　"]}]}`, wantErr: `findings[0].cases[0] is empty, null or only white space`},
		{name: "when ParseReview with a task finding with cases of the wrong type then returns an error naming them", input: `{"findings": [{"severity": "task", "title": "t", "cases": 1}]}`, wantErr: `findings[0].cases is not a JSON list: `},
		{name: "when ParseReview with an imo finding with a null tradeoff then returns an error naming it", input: `{"findings": [{"severity": "imo", "alternative": "a", "tradeoff": null}]}`, wantErr: `findings[0].tradeoff is empty, null or only white space`},
		{name: "when ParseReview with an imo finding with an evidence then returns an error naming it", input: `{"findings": [{"severity": "imo", "alternative": "a", "tradeoff": "t", "evidence": "e"}]}`, wantErr: `findings[0].evidence is not a field of an imo finding`},
		{name: "when ParseReview with a must finding that repeats a must finding of the latest review then returns it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "repeats": 2}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}, Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}}, want: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsUndisputed(2)},
		}}, wantErr: `<nil>`},
		{name: "when ParseReview with a must finding that repeats in the first round then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "repeats": 1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats 1 names no must finding of the latest review`},
		{name: "when ParseReview with a must finding that repeats a nit finding of the latest review then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "repeats": 1}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}, Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}}, wantErr: `findings[0].repeats 1 names no must finding of the latest review`},
		{name: "when ParseReview with a must finding that repeats an id past the latest review then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "repeats": 2}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}}}}, Saw: Unkept{}}, wantErr: `findings[0].repeats 2 names no must finding of the latest review`},
		{name: "when ParseReview with a must finding that repeats a string then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abcdef0"}], "evidence": "e", "fix": "f", "repeats": "1"}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats is of the wrong type: `},
		{name: "when ParseReview with a task finding that repeats then returns an error naming it", input: `{"findings": [{"severity": "task", "title": "t", "cases": ["c"], "repeats": 1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats is not a field of a task finding`},
		{name: "when ParseReview with an imo finding that repeats then returns an error naming it", input: `{"findings": [{"severity": "imo", "alternative": "a", "tradeoff": "t", "repeats": 1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats is not a field of an imo finding`},
		{name: "when ParseReview with a nit finding that repeats then returns an error naming it", input: `{"findings": [{"severity": "nit", "fix": "f", "repeats": 1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats is not a field of a nit finding`},
		{name: "when ParseReview with a second finding without a fix then returns an error naming its path", input: `{"findings": [{"severity": "nit", "fix": "f"}, {"severity": "nit"}]}`, wantErr: `findings[1] lacks "fix"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gathering, err := ParseReview([]byte(tt.input), tt.latest)
			got, judged := gathering.Judged(Violations{})

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(errors.Join(err, judged)), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReviewMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		review  Review
		want    string
		wantErr string
	}{
		{name: "when MarshalJSON with no findings then returns an empty list of findings", review: Review{Findings: []Finding{}}, want: `{"findings":[]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a finding of every severity then returns each with its severity", review: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Evidence: "e", Fix: "f", Repeats: RepeatsNothing{}},
			Task{Title: "t", Cases: []Word{"c"}},
			Imo{Alternative: "a", Tradeoff: "t"},
			Nit{Fix: "f"},
		}}, want: `{"findings":[{"severity":"must","policy":"p","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"},{"severity":"task","title":"t","cases":["c"]},{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a must finding caused by places then returns them", review: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{Commit{Sha: "abcdef0", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", CausedBy: []Place{Commit{Sha: "abcdef0", Part: BodyLine{Line: 2}}}, Repeats: RepeatsNothing{}},
		}}, want: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abcdef0"}],"evidence":"e","fix":"f","caused_by":[{"commit":"abcdef0","body-line":2}]}]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a finding of no severity then returns an error", review: Review{Findings: []Finding{nil}}, want: ``, wantErr: `the finding <nil> has no severity`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.review.MarshalJSON()

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseReviewWords(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []said
	}{
		{name: "when ParseReview with no findings then returns no text", input: `{"findings": []}`, want: []said{}},
		{name: "when ParseReview with a finding of each severity then returns their texts by path without policy and places", input: `{"findings": [
			{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f", "caused_by": [{"file": "b.go", "line": 2}]},
			{"severity": "task", "title": "t", "cases": ["c", "d"]},
			{"severity": "imo", "alternative": "a", "tradeoff": "o"},
			{"severity": "nit", "fix": "n"}]}`, want: []said{
			{path: "findings[0].evidence", word: "e"},
			{path: "findings[0].fix", word: "f"},
			{path: "findings[1].title", word: "t"},
			{path: "findings[1].cases[0]", word: "c"},
			{path: "findings[1].cases[1]", word: "d"},
			{path: "findings[2].alternative", word: "a"},
			{path: "findings[2].tradeoff", word: "o"},
			{path: "findings[3].fix", word: "n"},
		}},
		{name: "when ParseReview with findings of other violations then returns the texts that were read", input: `{"findings": [
			{"severity": "must", "at": [], "evidence": "e", "fix": ""},
			"n",
			{"severity": "task", "title": "t", "cases": ["", "d"], "x": 1}]}`, want: []said{
			{path: "findings[0].evidence", word: "e"},
			{path: "findings[2].title", word: "t"},
			{path: "findings[2].cases[1]", word: "d"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gathering, err := ParseReview([]byte(tt.input), FirstRound{})

			got := []said{}
			switch w := gathering.Words().(type) {
			case Worded:
				for _, s := range w.texts {
					got = append(got, said{path: s.path, word: s.word})
				}
			case Wordless:
			}
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestParseReviewPlaces(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Placement
	}{
		{name: "when ParseReview with no must finding then returns that nothing is placed", input: `{"findings": [{"severity": "nit", "fix": "f"}]}`, want: Unplaced{}},
		{name: "when ParseReview with a must finding at no place of the right shape then returns that nothing is placed", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f"}]}`, want: Unplaced{}},
		{name: "when ParseReview with a must finding then returns its places judged for extent and lateness", input: `{"findings": [{"severity": "nit", "fix": "f"}, {"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, want: Placed{
			judged: []spots{{finding: 1, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}},
			fresh:  []spots{{finding: 1, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}},
		}},
		{name: "when ParseReview with places of the wrong shape beside others then returns the others by their index", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}, {"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, want: Placed{
			judged: []spots{{finding: 0, field: "at", places: []spot{{index: 1, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}},
			fresh:  []spots{{finding: 0, field: "at", places: []spot{{index: 1, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}},
		}},
		{name: "when ParseReview with a must finding caused by places then returns the causes in place of at", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f", "caused_by": [{"file": "b.go", "line": 2}]}]}`, want: Placed{
			judged: []spots{{finding: 0, field: "caused_by", places: []spot{{index: 0, place: FileLine{File: "b.go", Line: 2, Side: NewSide{}}}}}},
			fresh:  []spots{{finding: 0, field: "caused_by", places: []spot{{index: 0, place: FileLine{File: "b.go", Line: 2, Side: NewSide{}}}}}},
		}},
		{name: "when ParseReview with a must finding caused by no place of the right shape then returns that nothing is placed", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f", "caused_by": [{"commit": "abc"}]}]}`, want: Unplaced{}},
		{name: "when ParseReview with a must finding that repeats then returns its places judged for extent alone", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f", "repeats": 1}]}`, want: Placed{
			judged: []spots{{finding: 0, field: "at", places: []spot{{index: 0, place: FileLine{File: "a.go", Line: 1, Side: NewSide{}}}}}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gathering, err := ParseReview([]byte(tt.input), FirstRound{})

			got := gathering.Places()

			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestParseReviewPolicies(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Naming
	}{
		{name: "when ParseReview with no finding naming a policy then returns that no policy is named", input: `{"findings": [{"severity": "nit", "fix": "f"}]}`, want: Unnamed{}},
		{name: "when ParseReview with a must finding of a policy of only white space then returns that no policy is named", input: `{"findings": [{"severity": "must", "policy": " ", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, want: Unnamed{}},
		{name: "when ParseReview with a must finding then returns its policy by its path", input: `{"findings": [{"severity": "nit", "fix": "f"}, {"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}]}`, want: Named{policies: []said{
			{path: "findings[1].policy", word: "p"},
		}}},
		{name: "when ParseReview with a policy on a finding not of its severity then returns it by its path", input: `{"findings": [{"severity": "nit", "fix": "f", "policy": "p", "a": 1}]}`, want: Named{policies: []said{
			{path: "findings[0].policy", word: "p"},
		}}},
		{name: "when ParseReview with a policy of the wrong type on a finding not of its severity then returns that no policy is named", input: `{"findings": [{"severity": "task", "title": "t", "cases": ["c"], "policy": 1}]}`, want: Unnamed{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gathering, err := ParseReview([]byte(tt.input), FirstRound{})

			var got Naming = Unnamed{}
			switch n := gathering.Policies().(type) {
			case Named:
				names := []said{}
				for _, s := range n.policies {
					names = append(names, said{path: s.path, word: s.word})
				}
				got = Named{policies: names}
			case Unnamed:
			}

			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestParseReviewGrades(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Grading
	}{
		{name: "when ParseReview with no finding then returns that no severity is given", input: `{"findings": []}`, want: Ungraded{}},
		{name: "when ParseReview with a finding of an unknown severity then returns that no severity is given", input: `{"findings": [{"severity": "should", "fix": "f"}]}`, want: Ungraded{}},
		{name: "when ParseReview with findings of known severities then returns each severity by its path", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f"}, {"severity": "should"}, {"severity": "nit"}]}`, want: Graded{severities: []said{
			{order: order{finding: 0}, path: "findings[0].severity", word: "must"},
			{order: order{finding: 2}, path: "findings[2].severity", word: "nit"},
		}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gathering, err := ParseReview([]byte(tt.input), FirstRound{})

			got := gathering.Grades()

			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, %v, want %#v", got, err, tt.want)
			}
		})
	}
}

func TestParseReviewViolations(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		limit    CommentLimit
		extent   Extent
		lateness Lateness
		policies Policies
		want     []string
	}{
		{name: "when ParseReview with a finding of several violations of its fields then returns each on a line of its own in the order of its fields", input: `{"findings": [{"x": 1, "fix": "", "evidence": "", "at": [{"commit": "abc"}, {"file": "a.go", "line": 0}], "severity": "must", "a": 2}]}`, limit: 10, want: []string{
			`findings[0] lacks "policy"`,
			`findings[0].at[0].commit: "abc" is not a sha of 7 or more hex digits`,
			`findings[0].at[1].line is 0, not a line number from 1`,
			`findings[0].evidence is empty, null or only white space`,
			`findings[0].fix is empty, null or only white space`,
			`findings[0].a is not a field of a must finding`,
			`findings[0].x is not a field of a must finding`,
		}},
		{name: "when ParseReview with a caused_by of no place and a repeats of no must finding then returns them after the fields", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "f", "caused_by": [], "repeats": 1, "title": "t"}]}`, limit: 10, extent: Extent{Lines: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}}}, policies: Policies{{ID: "p", Text: "t", Example: NoExample{}, Review: true}}, want: []string{
			`findings[0].caused_by holds no place`,
			`findings[0].title is not a field of a must finding`,
			`findings[0].repeats 1 names no must finding of the latest review`,
		}},
		{name: "when ParseReview with violations of several findings then returns them finding by finding in the order of the input", input: `{"findings": [{"severity": "nit", "fix": ""}, "f", {"severity": "should", "fix": ""}, {"fix": ""}, {"severity": "task", "title": "t", "cases": ["", "c", " "]}]}`, limit: 10, want: []string{
			`findings[0].fix is empty, null or only white space`,
			`findings[1] is not one JSON object`,
			`findings[2].severity "should" is none of must, task, imo and nit`,
			`findings[3] lacks "severity"`,
			`findings[4].cases[0] is empty, null or only white space`,
			`findings[4].cases[2] is empty, null or only white space`,
		}},
		{name: "when ParseReview with violations judged apart then returns them among those of their finding", input: `{"findings": [{"x": 1, "fix": "f", "evidence": "eeee", "at": [{"file": "README.md", "line": 1}], "policy": "p", "severity": "must"}, {"severity": "nit", "fix": ""}, {"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1}], "evidence": "e", "fix": "ffff"}]}`, limit: 3, extent: Extent{Lines: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}}}, lateness: Lateness{Since: Lines{}, Before: Lines{}}, policies: Policies{{ID: "p", Text: "t", Example: NoExample{}, Review: true}}, want: []string{
			`findings[0].evidence has 4 characters, more than max-comment-length 3`,
			`findings[0].x is not a field of a must finding`,
			`findings[0].at[0] {"file":"README.md","line":1} is outside the change`,
			`findings[0].at is late`,
			`findings[1].fix is empty, null or only white space`,
			`findings[2].fix has 4 characters, more than max-comment-length 3`,
			`findings[2].at is late`,
		}},
		{name: "when ParseReview with items of cases over the limit and empty then returns them in the order of the items", input: `{"findings": [{"severity": "task", "title": "t", "cases": ["aaaaaaaaaaa", ""]}]}`, limit: 10, want: []string{
			`findings[0].cases[0] has 11 characters, more than max-comment-length 10`,
			`findings[0].cases[1] is empty, null or only white space`,
		}},
		{name: "when ParseReview with policies not marked for review then returns each among the violations of its finding", input: `{"findings": [{"severity": "must", "policy": "u", "at": [{"file": "a.go", "line": 1}], "evidence": "", "fix": "f"}, {"severity": "nit", "fix": "f", "policy": "n", "z": 1}]}`, limit: 10, extent: Extent{Lines: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}}}, lateness: Lateness{Since: Lines{{File: "a.go", Line: 1, Side: NewSide{}}: {}}, Before: Lines{}}, policies: Policies{{ID: "u", Text: "t", Example: NoExample{}}}, want: []string{
			`findings[0].policy "u" is not marked for review`,
			`findings[0].evidence is empty, null or only white space`,
			`findings[1].policy is not a field of a nit finding`,
			`findings[1].policy "n" does not exist`,
			`findings[1].z is not a field of a nit finding`,
		}},
		{name: "when ParseReview with no violation then returns no error", input: `{"findings": [{"severity": "nit", "fix": "f"}]}`, limit: 10, want: []string{`<nil>`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gathering, err := ParseReview([]byte(tt.input), FirstRound{})
			judged := Violations{}
			switch w := gathering.Words().(type) {
			case Worded:
				judged = append(judged, tt.limit.Judge(w)...)
			case Wordless:
			}
			switch p := gathering.Places().(type) {
			case Placed:
				judged = append(judged, tt.extent.Judge(p)...)
				judged = append(judged, tt.lateness.Judge(p)...)
			case Unplaced:
			}
			switch n := gathering.Policies().(type) {
			case Named:
				judged = append(judged, tt.policies.Judge(n)...)
			case Unnamed:
			}

			_, violated := gathering.Judged(judged)

			got := []string{}
			for line := range strings.Lines(fmt.Sprint(violated)) {
				got = append(got, line)
			}
			matched := err == nil && len(got) == len(tt.want)
			for i := range min(len(got), len(tt.want)) {
				matched = matched && strings.HasPrefix(got[i], tt.want[i])
			}
			if !matched {
				t.Errorf("got %v, %v, want %v", violated, err, tt.want)
			}
		})
	}
}
