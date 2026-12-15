package change

import (
	"fmt"
	"strings"
)

type Subject struct {
	Commit CommitID
	Line   string
}

//sumtype:decl
type Squash interface {
	squash()
}

type Squashed struct{}

type Unsquashed struct {
	Subject Subject
}

func (Squashed) squash()   {}
func (Unsquashed) squash() {}

func ParseSubjects(log string) ([]Subject, error) {
	subjects := []Subject{}
	for line := range strings.Lines(log) {
		hash, subject, found := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		if !found {
			return nil, fmt.Errorf("the line %q of the log holds no subject after the commit", line)
		}
		commit, err := ParseCommitID(hash)
		if err != nil {
			return nil, fmt.Errorf("the line %q of the log names no commit: %w", line, err)
		}
		subjects = append(subjects, Subject{Commit: commit, Line: subject})
	}
	return subjects, nil
}

func ParseSquash(subjects []Subject) Squash {
	for _, subject := range subjects {
		if strings.HasPrefix(subject.Line, "fixup!") || strings.HasPrefix(subject.Line, "squash!") {
			return Unsquashed{Subject: subject}
		}
	}
	return Squashed{}
}
