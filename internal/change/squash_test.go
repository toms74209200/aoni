//go:build small

package change

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseSubjects(t *testing.T) {
	tests := []struct {
		name    string
		log     func(commits []CommitID, lines []string) string
		want    func(commits []CommitID, lines []string) []Subject
		wantErr string
	}{
		{name: "when ParseSubjects with no commits then returns none", log: func([]CommitID, []string) string { return "" }, want: func([]CommitID, []string) []Subject { return []Subject{} }, wantErr: `<nil>`},
		{name: "when ParseSubjects with a commit then returns its subject", log: func(commits []CommitID, lines []string) string { return string(commits[0]) + " " + lines[0] + "\n" }, want: func(commits []CommitID, lines []string) []Subject {
			return []Subject{{Commit: commits[0], Line: lines[0]}}
		}, wantErr: `<nil>`},
		{name: "when ParseSubjects with two commits then returns them in order", log: func(commits []CommitID, lines []string) string {
			return string(commits[0]) + " " + lines[0] + "\n" + string(commits[1]) + " " + lines[1] + "\n"
		}, want: func(commits []CommitID, lines []string) []Subject {
			return []Subject{{Commit: commits[0], Line: lines[0]}, {Commit: commits[1], Line: lines[1]}}
		}, wantErr: `<nil>`},
		{name: "when ParseSubjects with a commit of an empty subject then returns it", log: func(commits []CommitID, _ []string) string { return string(commits[0]) + " \n" }, want: func(commits []CommitID, _ []string) []Subject { return []Subject{{Commit: commits[0], Line: ""}} }, wantErr: `<nil>`},
		{name: "when ParseSubjects with a last line without a newline then returns it", log: func(commits []CommitID, lines []string) string { return string(commits[0]) + " " + lines[0] }, want: func(commits []CommitID, lines []string) []Subject {
			return []Subject{{Commit: commits[0], Line: lines[0]}}
		}, wantErr: `<nil>`},
		{name: "when ParseSubjects with a line of no subject then returns an error", log: func([]CommitID, []string) string { return "4b825dc642cb6eb9a060e54bf8d69288fbee4904\n" }, want: func([]CommitID, []string) []Subject { return nil }, wantErr: `the line "4b825dc642cb6eb9a060e54bf8d69288fbee4904\n" of the log holds no subject after the commit`},
		{name: "when ParseSubjects with a line of no commit then returns an error", log: func([]CommitID, []string) string { return "4b825dc Add a\n" }, want: func([]CommitID, []string) []Subject { return nil }, wantErr: `the line "4b825dc Add a\n" of the log names no commit: "4b825dc" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(first uint, second uint, one uint, other uint) bool {
				firstID, secondID := sha1.Sum(fmt.Append(nil, first)), sha1.Sum(fmt.Append(nil, second))
				commits := []CommitID{CommitID(hex.EncodeToString(firstID[:])), CommitID(hex.EncodeToString(secondID[:]))}
				lines := []string{fmt.Sprint(one, " ", other), fmt.Sprint(other, " ", one)}
				got, err := ParseSubjects(tt.log(commits, lines))

				return reflect.DeepEqual(got, tt.want(commits, lines)) && fmt.Sprint(err) == tt.wantErr
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseSquash(t *testing.T) {
	tests := []struct {
		name  string
		marks []string
		want  func([]Subject) Squash
	}{
		{name: "when ParseSquash with no commits then returns Squashed", marks: []string{}, want: func([]Subject) Squash { return Squashed{} }},
		{name: "when ParseSquash with a subject starting with fixup! then returns Unsquashed naming it", marks: []string{"fixup! "}, want: func(subjects []Subject) Squash { return Unsquashed{Subject: subjects[0]} }},
		{name: "when ParseSquash with a subject starting with squash! then returns Unsquashed naming it", marks: []string{"squash! "}, want: func(subjects []Subject) Squash { return Unsquashed{Subject: subjects[0]} }},
		{name: "when ParseSquash with fixup! after the start of a subject then returns Squashed", marks: []string{"Refuse fixup! "}, want: func([]Subject) Squash { return Squashed{} }},
		{name: "when ParseSquash with squash! after the start of a subject then returns Squashed", marks: []string{"Refuse squash! "}, want: func([]Subject) Squash { return Squashed{} }},
		{name: "when ParseSquash with fixup without the mark then returns Squashed", marks: []string{"fixup "}, want: func([]Subject) Squash { return Squashed{} }},
		{name: "when ParseSquash with an amend! subject then returns Squashed", marks: []string{"amend! "}, want: func([]Subject) Squash { return Squashed{} }},
		{name: "when ParseSquash with a fixup! commit after others then returns Unsquashed naming it", marks: []string{"", "fixup! "}, want: func(subjects []Subject) Squash { return Unsquashed{Subject: subjects[1]} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(seed uint, word uint) bool {
				subjects := []Subject{}
				for i, mark := range tt.marks {
					id := sha1.Sum(fmt.Append(nil, seed, i))
					subjects = append(subjects, Subject{Commit: CommitID(hex.EncodeToString(id[:])), Line: mark + fmt.Sprint(word, i)})
				}

				return ParseSquash(subjects) == tt.want(subjects)
			}

			err := quick.Check(property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
