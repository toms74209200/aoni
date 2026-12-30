package change

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"slices"
	"time"
)

//sumtype:decl
type Archiving interface {
	archiving()
}

type ArchivingFailed struct {
	Err error
}

func (Replacing) archiving()       {}
func (LeftOut) archiving()         {}
func (ArchivingFailed) archiving() {}

func ParseArchiving(remote string, at time.Time, list func() GitRun, fetch func(refs string) GitRun, tell func(objects string) GitRun, show func(commits string) (io.Reader, error), open func() (io.ReadWriteCloser, error), commit func(stream io.Reader) GitRun, replace func(arguments []string) GitRun, name func() string) iter.Seq[Archiving] {
	return func(yield func(Archiving) bool) {
		tried, failed, named := map[string]PastMonth{}, map[string]error{}, map[string]bool{}
		for {
			listed, err := list().Output()
			if err != nil {
				for _, month := range slices.Sorted(maps.Keys(failed)) {
					err = errors.Join(err, failed[month])
				}
				yield(ArchivingFailed{Err: err})
				return
			}
			months := ParsePastMonths(listed, at)
			next := slices.IndexFunc(months, func(m PastMonth) bool {
				before := tried[m.Month]
				return !slices.Equal(before.Archives, m.Archives) || !slices.Equal(before.Clones, m.Clones)
			})
			if next < 0 {
				for _, month := range months {
					if err, left := failed[month.Month]; left && !yield(ArchivingFailed{Err: err}) {
						return
					}
				}
				return
			}
			month := months[next].Month
			tried[month] = months[next]
			delete(failed, month)
			refs, err := ParseMonthRefs(months[next], fetch, tell)
			if err != nil {
				failed[month] = fmt.Errorf("the month %s: %w", month, err)
				continue
			}
			for _, ref := range refs.NoCommits {
				if !named[ref] && !yield(LeftOut{Ref: ref, Why: errors.New("it points at no commit")}) {
					return
				}
				named[ref] = true
			}
			if len(refs.Clones) == 0 && len(refs.Archives) < 2 {
				continue
			}
			replacing, err := ParseReplacing(refs, "refs/aoni/telemetry/"+month+"/archive-"+name(), at, show, open, commit)
			if err != nil {
				failed[month] = fmt.Errorf("the month %s: %w", month, err)
				continue
			}
			if !yield(replacing) {
				return
			}
			if _, err := replace(replacing.Push(remote)).Output(); err != nil {
				failed[month] = fmt.Errorf("the month %s: %w", month, err)
			}
		}
	}
}
