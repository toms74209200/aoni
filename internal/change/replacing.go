package change

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

const mostRefsOfPush = 500

type Replacing struct {
	Refs    []CommitRef
	Archive CommitRef
}

func ParseReplacing(month MonthRefs, archive string, at time.Time, show func(commits string) (io.Reader, error), open func() (io.ReadWriteCloser, error), commit func(stream io.Reader) GitRun) (Replacing, error) {
	replaced := slices.Concat(month.Archives, month.Clones)
	replaced = replaced[:min(len(replaced), mostRefsOfPush)]
	ofArchives := min(len(month.Archives), len(replaced))
	var archives, clones strings.Builder
	for index, ref := range replaced {
		if index < ofArchives {
			fmt.Fprintln(&archives, ref.Commit)
			continue
		}
		fmt.Fprintln(&clones, ref.Commit)
	}
	inArchives, err := show(archives.String())
	if err != nil {
		return Replacing{}, err
	}
	inClones, err := show(clones.String())
	if err != nil {
		return Replacing{}, err
	}
	stream, err := open()
	if err != nil {
		return Replacing{}, err
	}
	missing, err := ParseArchive(replaced[:ofArchives], ParseFiles(inArchives), ParseFiles(inClones), at, stream)
	if err != nil {
		return Replacing{}, errors.Join(err, stream.Close())
	}
	told, err := commit(stream).Output()
	if err := errors.Join(err, stream.Close()); err != nil {
		return Replacing{}, err
	}
	made, err := ParseCommitID(strings.TrimSpace(told))
	if err != nil {
		return Replacing{}, fmt.Errorf("git told no commit of the archive: %w", err)
	}
	inArchive, err := show(string(made) + "\n")
	if err != nil {
		return Replacing{}, err
	}
	for line, err := range ParseSharedLines(inArchive) {
		if err != nil {
			return Replacing{}, err
		}
		delete(missing, line)
	}
	if len(missing) > 0 {
		return Replacing{}, fmt.Errorf("the archive git kept lacks %d of the lines it was made of", len(missing))
	}
	return Replacing{Refs: replaced, Archive: CommitRef{Name: archive, Commit: made}}, nil
}

func (r Replacing) Push(remote string) []string {
	leases, refspecs := []string{}, []string{remote, string(r.Archive.Commit) + ":" + r.Archive.Name}
	for _, ref := range r.Refs {
		leases = append(leases, fmt.Sprintf("--force-with-lease=%s:%s", ref.Name, ref.Commit))
		refspecs = append(refspecs, ":"+ref.Name)
	}
	return slices.Concat(leases, refspecs)
}
