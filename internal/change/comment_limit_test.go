//go:build small

package change

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseCommentLimit(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		want     CommentLimit
		wantErr  string
	}{
		{name: "when ParseCommentLimit with no settings then returns the limit of 500", settings: "", want: 500, wantErr: `<nil>`},
		{name: "when ParseCommentLimit with a findings table without the key then returns the limit of 500", settings: "[state-machine.review.findings]\nno-late-must = false\n", want: 500, wantErr: `<nil>`},
		{name: "when ParseCommentLimit with max-comment-length 10 then returns the limit of 10", settings: "state-machine.review.findings.max-comment-length = 10\n", want: 10, wantErr: `<nil>`},
		{name: "when ParseCommentLimit with an inline max-comment-length 1 then returns the limit of 1", settings: "state-machine = { review = { findings = { max-comment-length = 1 } } }\n", want: 1, wantErr: `<nil>`},
		{name: "when ParseCommentLimit with max-comment-length 0 then returns an error", settings: "state-machine.review.findings.max-comment-length = 0\n", want: 0, wantErr: `[state-machine.review.findings] max-comment-length 0 of .shampoo/settings.toml is less than one`},
		{name: "when ParseCommentLimit with max-comment-length -1 then returns an error", settings: "state-machine.review.findings.max-comment-length = -1\n", want: 0, wantErr: `[state-machine.review.findings] max-comment-length -1 of .shampoo/settings.toml is less than one`},
		{name: "when ParseCommentLimit with a max-comment-length that is a string then returns an error", settings: "state-machine.review.findings.max-comment-length = \"500\"\n", want: 0, wantErr: `[state-machine.review.findings] max-comment-length of .shampoo/settings.toml is not an integer`},
		{name: "when ParseCommentLimit with a max-comment-length that is a float then returns an error", settings: "state-machine.review.findings.max-comment-length = 1.5\n", want: 0, wantErr: `[state-machine.review.findings] max-comment-length of .shampoo/settings.toml is not an integer`},
		{name: "when ParseCommentLimit with findings that are an integer then returns an error", settings: "state-machine.review.findings = 3\n", want: 0, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review.findings] a table: `},
		{name: "when ParseCommentLimit with settings that are not TOML then returns an error", settings: "[state-machine.review.findings\n", want: 0, wantErr: `.shampoo/settings.toml is not TOML in the shape of the settings, with [state-machine.review.findings] a table: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCommentLimit([]byte(tt.settings))

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestReviewWords(t *testing.T) {
	tests := []struct {
		name   string
		review Review
		want   Wording
	}{
		{name: "when Words with a review of no findings then returns that it has no words", review: Review{Findings: []Finding{}}, want: Wordless{}},
		{name: "when Words with a review of a finding of each severity then returns their texts by path without policy and places", review: Review{Findings: []Finding{
			Must{Policy: "p", At: []Place{FileLine{File: "a.go", Line: 1, Side: NewSide{}}}, Evidence: "e", Fix: "f", CausedBy: []Place{FileLine{File: "b.go", Line: 2, Side: NewSide{}}}, Repeats: RepeatsNothing{}},
			Task{Title: "t", Cases: []Word{"c", "d"}},
			Imo{Alternative: "a", Tradeoff: "o"},
			Nit{Fix: "n"},
		}}, want: Worded{texts: []said{
			{path: "findings[0].evidence", word: "e"},
			{path: "findings[0].fix", word: "f"},
			{path: "findings[1].title", word: "t"},
			{path: "findings[1].cases[0]", word: "c"},
			{path: "findings[1].cases[1]", word: "d"},
			{path: "findings[2].alternative", word: "a"},
			{path: "findings[2].tradeoff", word: "o"},
			{path: "findings[3].fix", word: "n"},
		}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.review.Words()

			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDisputeWords(t *testing.T) {
	tests := []struct {
		name    string
		dispute Dispute
		want    Worded
	}{
		{name: "when Words with a dispute then returns its reason by path", dispute: Dispute{Reason: "r"}, want: Worded{texts: []said{{path: "reason", word: "r"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.dispute.Words()

			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCommentLimitJudge(t *testing.T) {
	tests := []struct {
		name    string
		limit   CommentLimit
		worded  Worded
		wantErr string
	}{
		{name: "when Judge with texts at the limit in ASCII then returns no error", limit: 3, worded: Worded{texts: []said{{path: "findings[0].fix", word: "aaa"}}}, wantErr: `<nil>`},
		{name: "when Judge with a text at the limit in code points of several bytes then returns no error", limit: 3, worded: Worded{texts: []said{{path: "findings[0].fix", word: "あéあ"}}}, wantErr: `<nil>`},
		{name: "when Judge with a text one over the limit then returns an error naming its path", limit: 3, worded: Worded{texts: []said{{path: "findings[0].fix", word: "aaaa"}}}, wantErr: `findings[0].fix has 4 characters, more than max-comment-length 3 of [state-machine.review.findings] of .shampoo/settings.toml; shorten it and record it again`},
		{name: "when Judge with a text in code points of several bytes one over the limit then returns an error naming its path", limit: 3, worded: Worded{texts: []said{{path: "reason", word: "ああああ"}}}, wantErr: `reason has 4 characters, more than max-comment-length 3 of [state-machine.review.findings] of .shampoo/settings.toml; shorten it and record it again`},
		{name: "when Judge with the second text over the limit then returns an error naming the second", limit: 3, worded: Worded{texts: []said{{path: "findings[0].fix", word: "a"}, {path: "findings[1].cases[0]", word: "aaaa"}}}, wantErr: `findings[1].cases[0] has 4 characters, more than max-comment-length 3 of [state-machine.review.findings] of .shampoo/settings.toml; shorten it and record it again`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.limit.Judge(tt.worded)

			if fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}
