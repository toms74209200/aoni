//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseSubjects(t *testing.T) {
	tests := []struct {
		name    string
		log     string
		want    []Subject
		wantErr string
	}{
		{name: "when ParseSubjects with no commits then returns none", log: "", want: []Subject{}, wantErr: `<nil>`},
		{name: "when ParseSubjects with a commit then returns its subject", log: "4b825dc642cb6eb9a060e54bf8d69288fbee4904 fixup! Change greeting.txt\n", want: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "fixup! Change greeting.txt"}}, wantErr: `<nil>`},
		{name: "when ParseSubjects with two commits then returns them in order", log: "4b825dc642cb6eb9a060e54bf8d69288fbee4904 Add b\n6ef19b41225c5369f1c104d45d8d85efa9b057b5 Add a\n", want: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "Add b"}, {Commit: "6ef19b41225c5369f1c104d45d8d85efa9b057b5", Line: "Add a"}}, wantErr: `<nil>`},
		{name: "when ParseSubjects with a commit of an empty subject then returns it", log: "4b825dc642cb6eb9a060e54bf8d69288fbee4904 \n", want: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: ""}}, wantErr: `<nil>`},
		{name: "when ParseSubjects with a last line without a newline then returns it", log: "4b825dc642cb6eb9a060e54bf8d69288fbee4904 Add a", want: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "Add a"}}, wantErr: `<nil>`},
		{name: "when ParseSubjects with a line of no subject then returns an error", log: "4b825dc642cb6eb9a060e54bf8d69288fbee4904\n", want: nil, wantErr: `the line "4b825dc642cb6eb9a060e54bf8d69288fbee4904\n" of the log holds no subject after the commit`},
		{name: "when ParseSubjects with a line of no commit then returns an error", log: "4b825dc Add a\n", want: nil, wantErr: `the line "4b825dc Add a\n" of the log names no commit: "4b825dc" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSubjects(tt.log)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestParseSquash(t *testing.T) {
	tests := []struct {
		name     string
		subjects []Subject
		want     Squash
	}{
		{name: "when ParseSquash with no commits then returns Squashed", subjects: []Subject{}, want: Squashed{}},
		{name: "when ParseSquash with a subject starting with fixup! then returns Unsquashed naming it", subjects: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "fixup! Change greeting.txt"}}, want: Unsquashed{Subject: Subject{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "fixup! Change greeting.txt"}}},
		{name: "when ParseSquash with a subject starting with squash! then returns Unsquashed naming it", subjects: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "squash! Change greeting.txt"}}, want: Unsquashed{Subject: Subject{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "squash! Change greeting.txt"}}},
		{name: "when ParseSquash with fixup! after the start of a subject then returns Squashed", subjects: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "Refuse fixup! commits before PR"}}, want: Squashed{}},
		{name: "when ParseSquash with squash! after the start of a subject then returns Squashed", subjects: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "Refuse squash! commits before PR"}}, want: Squashed{}},
		{name: "when ParseSquash with fixup without the mark then returns Squashed", subjects: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "fixup Change greeting.txt"}}, want: Squashed{}},
		{name: "when ParseSquash with an amend! subject then returns Squashed", subjects: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "amend! Change greeting.txt"}}, want: Squashed{}},
		{name: "when ParseSquash with a fixup! commit after others then returns Unsquashed naming it", subjects: []Subject{{Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Line: "Add b"}, {Commit: "6ef19b41225c5369f1c104d45d8d85efa9b057b5", Line: "fixup! Add a"}}, want: Unsquashed{Subject: Subject{Commit: "6ef19b41225c5369f1c104d45d8d85efa9b057b5", Line: "fixup! Add a"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseSquash(tt.subjects)

			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
