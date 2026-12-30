package change

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type CommitRef struct {
	Name   string
	Commit CommitID
}

type MonthRefs struct {
	Archives  []CommitRef
	Clones    []CommitRef
	NoCommits []string
}

func ParseMonthRefs(month PastMonth, fetch func(refs string) GitRun, tell func(objects string) GitRun) (MonthRefs, error) {
	var names, objects strings.Builder
	asked := slices.Concat(month.Archives, month.Clones)
	for _, ref := range asked {
		fmt.Fprintln(&names, ref.Name)
		fmt.Fprintln(&objects, ref.Object, ref.Name)
	}
	if _, err := fetch(names.String()).Output(); err != nil {
		return MonthRefs{}, err
	}
	told, err := tell(objects.String()).Output()
	if err != nil {
		return MonthRefs{}, err
	}
	refs, err := ParseTelemetryRefs(told)
	if err != nil {
		return MonthRefs{}, err
	}
	if !slices.EqualFunc(refs, asked, func(is TelemetryRef, was RemoteRef) bool { return is.Name == was.Name }) {
		return MonthRefs{}, errors.New("git does not have what the refs pointed at when they were read")
	}
	read := MonthRefs{}
	for index, ref := range refs {
		switch tip := ref.Tip.(type) {
		case AtNoCommit:
			read.NoCommits = append(read.NoCommits, ref.Name)
		case AtCommit:
			if index < len(month.Archives) {
				read.Archives = append(read.Archives, CommitRef{Name: ref.Name, Commit: tip.Commit})
				continue
			}
			read.Clones = append(read.Clones, CommitRef{Name: ref.Name, Commit: tip.Commit})
		}
	}
	return read, nil
}
