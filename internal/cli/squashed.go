package cli

import (
	"fmt"

	"github.com/toms74209200/aoni/internal/change"
)

func (o outside) squashed(created change.Known, then func() (int, error)) (int, error) {
	log, err := o.subjects(created)
	if err != nil {
		return 2, fmt.Errorf("cannot read the commits of the branch since its creation: %w", err)
	}
	listed, err := change.ParseSubjects(log)
	if err != nil {
		return 2, fmt.Errorf("git gave no commits of the branch: %w", err)
	}
	switch s := change.ParseSquash(listed).(type) {
	case change.Unsquashed:
		return 1, fmt.Errorf("the commit %s %q on the branch is left to squash; the change moves into PR once git rebase --autosquash squashes it", s.Subject.Commit, s.Subject.Line)
	case change.Squashed:
	}
	return then()
}
