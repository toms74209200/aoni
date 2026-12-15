//go:build small

package change

import (
	"encoding/json"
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
			want := Review{Findings: []Finding{Nit{Fix: string(first) + fix}}}
			input, err := json.Marshal(map[string][]map[string]string{"findings": {{"severity": "nit", "fix": string(first) + fix}}})
			if err != nil {
				return false
			}
			got, err := ParseReview(input, FirstRound{})
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseReview with a must finding at any line of a file then returns it", property: func(file string, first rune, line uint16) bool {
			want := Review{Findings: []Finding{Must{Policy: "p", At: []Place{FileLine{File: string(first) + file, Line: int(line) + 1, Side: NewSide{}}}, Evidence: "e", Fix: "f"}}}
			input, err := json.Marshal(map[string][]map[string]any{"findings": {{"severity": "must", "policy": "p", "at": []map[string]any{{"file": string(first) + file, "line": int(line) + 1}}, "evidence": "e", "fix": "f"}}})
			if err != nil {
				return false
			}
			got, err := ParseReview(input, FirstRound{})
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseReview with a must finding at any line of a commit message then returns it", property: func(sha string, first rune, line uint16) bool {
			want := Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: string(first) + sha, Part: BodyLine{Line: int(line) + 1}}}, Evidence: "e", Fix: "f"}}}
			input, err := json.Marshal(map[string][]map[string]any{"findings": {{"severity": "must", "policy": "p", "at": []map[string]any{{"commit": string(first) + sha, "body-line": int(line) + 1}}, "evidence": "e", "fix": "f"}}})
			if err != nil {
				return false
			}
			got, err := ParseReview(input, FirstRound{})
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseReview with a nit finding holding a key of no severity then returns an error naming its path", property: func(first rune, rest string) bool {
			key := "x" + string(first) + rest
			input, err := json.Marshal(map[string][]map[string]string{"findings": {{"severity": "nit", "fix": "f", key: "v"}}})
			if err != nil {
				return false
			}
			_, err = ParseReview(input, FirstRound{})
			return fmt.Sprint(err) == fmt.Sprintf("findings[0].%s is not a field of a nit finding", key)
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
			Must{Policy: "functions", At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Evidence: "e", Fix: "f"},
			Task{Title: "t", Cases: []string{"c", "d"}},
			Imo{Alternative: "a", Tradeoff: "t"},
			Nit{Fix: "f"},
		}}, wantErr: `<nil>`},
		{name: "when ParseReview with a must finding at every kind of place then returns the places", input: `{"findings": [{"severity": "must", "policy": "p", "at": [
			{"file": "a.go", "line": 2},
			{"file": "a.go", "line": 3, "side": "old"},
			{"commit": "abc"},
			{"commit": "abc", "body-line": 4}], "evidence": "e", "fix": "f"}]}`, want: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{
				FileLine{File: "a.go", Line: 2, Side: NewSide{}},
				FileLine{File: "a.go", Line: 3, Side: OldSide{}},
				Commit{Sha: "abc", Part: WholeCommit{}},
				Commit{Sha: "abc", Part: BodyLine{Line: 4}},
			}, Evidence: "e", Fix: "f"},
		}}, wantErr: `<nil>`},
		{name: "when ParseReview with a must finding caused by places then returns them", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "caused_by": [{"file": "b.go", "line": 5, "side": "old"}]}]}`, want: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{Commit{Sha: "abc", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", CausedBy: []Place{FileLine{File: "b.go", Line: 5, Side: OldSide{}}}},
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
		{name: "when ParseReview with a must finding without a policy then returns an error naming it", input: `{"findings": [{"severity": "must", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0] lacks "policy"`},
		{name: "when ParseReview with a must finding with an empty evidence then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "", "fix": "f"}]}`, wantErr: `findings[0].evidence is empty or null`},
		{name: "when ParseReview with a must finding with a fix of the wrong type then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": 1}]}`, wantErr: `findings[0].fix is of the wrong type: `},
		{name: "when ParseReview with a must finding at no place then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at holds no place`},
		{name: "when ParseReview with a must finding with a title then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "title": "t"}]}`, wantErr: `findings[0].title is not a field of a must finding`},
		{name: "when ParseReview with a must finding at an empty object then returns an error naming the place", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0] lacks "file"`},
		{name: "when ParseReview with a must finding at a file without a line then returns an error naming the place", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0] lacks "line"`},
		{name: "when ParseReview with a must finding at a line that is not a number then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": "1"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].line is of the wrong type: `},
		{name: "when ParseReview with a must finding at line zero then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 0}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].line is 0, not a line number from 1`},
		{name: "when ParseReview with a must finding at a line on an unknown side then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1, "side": "left"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].side "left" is not "old", the side of a removed line`},
		{name: "when ParseReview with a must finding at a line on a side that is a number then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1, "side": 1}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].side is of the wrong type: `},
		{name: "when ParseReview with a must finding at a line with a commit then returns an error naming the line", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"file": "a.go", "line": 1, "commit": "abc"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].file is not a field of a commit`},
		{name: "when ParseReview with a must finding at a commit with a side then returns an error naming the side", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc", "side": "old"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].side is not a field of a commit`},
		{name: "when ParseReview with a must finding at a line of a commit message that is not a number then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc", "body-line": "1"}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].body-line is of the wrong type: `},
		{name: "when ParseReview with a must finding at an empty commit then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": ""}], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0].commit is empty or null`},
		{name: "when ParseReview with a must finding at a string then returns an error naming the place", input: `{"findings": [{"severity": "must", "policy": "p", "at": ["a.go:1"], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0] is not one JSON object: `},
		{name: "when ParseReview with a must finding at a null place then returns an error naming the place", input: `{"findings": [{"severity": "must", "policy": "p", "at": [null], "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at[0] is not one JSON object: null`},
		{name: "when ParseReview with a must finding at a place outside a list then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": {"commit": "abc"}, "evidence": "e", "fix": "f"}]}`, wantErr: `findings[0].at is not a JSON list: `},
		{name: "when ParseReview with a must finding caused by no place then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "caused_by": []}]}`, wantErr: `findings[0].caused_by holds no place`},
		{name: "when ParseReview with a must finding caused by a line on an unknown side then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "caused_by": [{"commit": "abc"}, {"file": "a.go", "line": 1, "side": "left"}]}]}`, wantErr: `findings[0].caused_by[1].side "left" is not "old", the side of a removed line`},
		{name: "when ParseReview with a task finding caused by a line then returns an error naming it", input: `{"findings": [{"severity": "task", "title": "t", "cases": ["c"], "caused_by": [{"file": "a.go", "line": 1}]}]}`, wantErr: `findings[0].caused_by is not a field of a task finding`},
		{name: "when ParseReview with a task finding without cases then returns an error naming them", input: `{"findings": [{"severity": "task", "title": "t"}]}`, wantErr: `findings[0] lacks "cases"`},
		{name: "when ParseReview with a task finding with no case then returns an error naming the cases", input: `{"findings": [{"severity": "task", "title": "t", "cases": []}]}`, wantErr: `findings[0].cases holds no case, or an empty or null one`},
		{name: "when ParseReview with a task finding with an empty case then returns an error naming the cases", input: `{"findings": [{"severity": "task", "title": "t", "cases": ["c", ""]}]}`, wantErr: `findings[0].cases holds no case, or an empty or null one`},
		{name: "when ParseReview with a task finding with cases of the wrong type then returns an error naming them", input: `{"findings": [{"severity": "task", "title": "t", "cases": 1}]}`, wantErr: `findings[0].cases is of the wrong type: `},
		{name: "when ParseReview with an imo finding with a null tradeoff then returns an error naming it", input: `{"findings": [{"severity": "imo", "alternative": "a", "tradeoff": null}]}`, wantErr: `findings[0].tradeoff is empty or null`},
		{name: "when ParseReview with an imo finding with an evidence then returns an error naming it", input: `{"findings": [{"severity": "imo", "alternative": "a", "tradeoff": "t", "evidence": "e"}]}`, wantErr: `findings[0].evidence is not a field of an imo finding`},
		{name: "when ParseReview with a must finding that repeats a must finding of the latest review then returns it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "repeats": 2}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}, Must{Policy: "p", At: []Place{Commit{Sha: "abc", Part: WholeCommit{}}}, Evidence: "e", Fix: "f"}}}, Saw: Unkept{}}, want: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{Commit{Sha: "abc", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: 2},
		}}, wantErr: `<nil>`},
		{name: "when ParseReview with a must finding that repeats in the first round then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "repeats": 1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats 1 names no must finding of the latest review`},
		{name: "when ParseReview with a must finding that repeats a nit finding of the latest review then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "repeats": 1}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}, Must{Policy: "p", At: []Place{Commit{Sha: "abc", Part: WholeCommit{}}}, Evidence: "e", Fix: "f"}}}, Saw: Unkept{}}, wantErr: `findings[0].repeats 1 names no must finding of the latest review`},
		{name: "when ParseReview with a must finding that repeats an id past the latest review then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "repeats": 2}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "abc", Part: WholeCommit{}}}, Evidence: "e", Fix: "f"}}}, Saw: Unkept{}}, wantErr: `findings[0].repeats 2 names no must finding of the latest review`},
		{name: "when ParseReview with a must finding that repeats a string then returns an error naming it", input: `{"findings": [{"severity": "must", "policy": "p", "at": [{"commit": "abc"}], "evidence": "e", "fix": "f", "repeats": "1"}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats is of the wrong type: `},
		{name: "when ParseReview with a task finding that repeats then returns an error naming it", input: `{"findings": [{"severity": "task", "title": "t", "cases": ["c"], "repeats": 1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats is not a field of a task finding`},
		{name: "when ParseReview with an imo finding that repeats then returns an error naming it", input: `{"findings": [{"severity": "imo", "alternative": "a", "tradeoff": "t", "repeats": 1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats is not a field of an imo finding`},
		{name: "when ParseReview with a nit finding that repeats then returns an error naming it", input: `{"findings": [{"severity": "nit", "fix": "f", "repeats": 1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats is not a field of a nit finding`},
		{name: "when ParseReview with a second finding without a fix then returns an error naming its path", input: `{"findings": [{"severity": "nit", "fix": "f"}, {"severity": "nit"}]}`, wantErr: `findings[1] lacks "fix"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseReview([]byte(tt.input), tt.latest)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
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
			Must{Policy: "p", At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Evidence: "e", Fix: "f"},
			Task{Title: "t", Cases: []string{"c"}},
			Imo{Alternative: "a", Tradeoff: "t"},
			Nit{Fix: "f"},
		}}, want: `{"findings":[{"severity":"must","policy":"p","at":[{"file":"a.go","line":1}],"evidence":"e","fix":"f"},{"severity":"task","title":"t","cases":["c"]},{"severity":"imo","alternative":"a","tradeoff":"t"},{"severity":"nit","fix":"f"}]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a must finding caused by places then returns them", review: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{Commit{Sha: "abc", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", CausedBy: []Place{Commit{Sha: "abc", Part: BodyLine{Line: 2}}}},
		}}, want: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"abc"}],"evidence":"e","fix":"f","caused_by":[{"commit":"abc","body-line":2}]}]}`, wantErr: `<nil>`},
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

func TestParseRecordProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseRecord with any tree then returns the review with the tree kept", property: func(id [20]byte) bool {
			tree := Tree(fmt.Sprintf("%x", id))
			want := ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: tree}}
			input, err := json.Marshal(map[string]any{"findings": []any{}, "tree": tree})
			if err != nil {
				return false
			}
			got, err := ParseRecord(input, FirstRound{})
			return err == nil && reflect.DeepEqual(got, want)
		}},
		{name: "when ParseRecord with the record of any kept tree then returns the record", property: func(id [20]byte, fix string, first rune) bool {
			want := ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: string(first) + fix}}}, Saw: Kept{Tree: Tree(fmt.Sprintf("%x", id))}}
			content, err := json.Marshal(want)
			if err != nil {
				return false
			}
			got, err := ParseRecord(content, FirstRound{})
			return err == nil && reflect.DeepEqual(got, want)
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

func TestParseRecord(t *testing.T) {
	tests := []struct {
		name    string
		content string
		latest  Latest
		want    ReviewRecord
		wantErr string
	}{
		{name: "when ParseRecord with a review recorded before aoni kept its tree then returns it with no tree kept", content: `{"findings":[{"severity":"nit","fix":"f"}]}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{Nit{Fix: "f"}}}, Saw: Unkept{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a tree then returns it kept", content: `{"findings":[],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, latest: FirstRound{}, want: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a must finding that repeats a must finding of the latest review then returns it", content: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"c"}],"evidence":"e","fix":"f","repeats":1}]}`, latest: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "c", Part: WholeCommit{}}}, Evidence: "e", Fix: "f"}}}, Saw: Unkept{}}, want: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "c", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: 1}}}, Saw: Unkept{}}, wantErr: `<nil>`},
		{name: "when ParseRecord with a must finding that repeats in the first round then returns an error naming it", content: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"c"}],"evidence":"e","fix":"f","repeats":1}]}`, latest: FirstRound{}, wantErr: `findings[0].repeats 1 names no must finding of the latest review`},
		{name: "when ParseRecord with a tree that is not an object id then returns an error naming it", content: `{"findings":[],"tree":"t"}`, latest: FirstRound{}, wantErr: `tree: "t" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseRecord with a tree that is a number then returns an error naming it", content: `{"findings":[],"tree":1}`, latest: FirstRound{}, wantErr: `tree is of the wrong type: `},
		{name: "when ParseRecord with a tree but no findings then returns an error naming the findings", content: `{"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, latest: FirstRound{}, wantErr: `the review lacks "findings"`},
		{name: "when ParseRecord with a key besides the findings and the tree then returns an error naming it", content: `{"findings":[],"verdict":"ok"}`, latest: FirstRound{}, wantErr: `verdict is not a field of the review`},
		{name: "when ParseRecord with content that is not JSON then returns an error", content: `findings: []`, latest: FirstRound{}, wantErr: `the review is not one JSON object: `},
		{name: "when ParseRecord with JSON null then returns an error", content: `null`, latest: FirstRound{}, wantErr: `the review is not one JSON object: null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRecord([]byte(tt.content), tt.latest)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReviewRecordMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		record  ReviewRecord
		want    string
		wantErr string
	}{
		{name: "when MarshalJSON with a kept tree then returns the findings with the tree", record: ReviewRecord{Review: Review{Findings: []Finding{Must{Policy: "p", At: []Place{Commit{Sha: "c", Part: WholeCommit{}}}, Evidence: "e", Fix: "f", Repeats: 1}}}, Saw: Kept{Tree: "4b825dc642cb6eb9a060e54bf8d69288fbee4904"}}, want: `{"findings":[{"severity":"must","policy":"p","at":[{"commit":"c"}],"evidence":"e","fix":"f","repeats":1}],"tree":"4b825dc642cb6eb9a060e54bf8d69288fbee4904"}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with no tree kept then returns the findings alone", record: ReviewRecord{Review: Review{Findings: []Finding{}}, Saw: Unkept{}}, want: `{"findings":[]}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a finding of no severity then returns an error", record: ReviewRecord{Review: Review{Findings: []Finding{nil}}, Saw: Unkept{}}, want: ``, wantErr: `the review cannot be recorded: json: error calling MarshalJSON for type *change.Review: the finding <nil> has no severity`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.record.MarshalJSON()

			if string(got) != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
