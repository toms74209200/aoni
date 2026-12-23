package change

import (
	"fmt"
	"strings"
)

type Locating struct {
	Saw     Kept
	Outside Violations
}

func ParseLocating(places Placement, headCommit func() ([]byte, error), diffTo func(CommitID) ([]byte, error), commitsTo func(CommitID) ([]byte, error)) (Locating, error) {
	read, err := headCommit()
	if err != nil {
		return Locating{}, fmt.Errorf("cannot read the tree of the branch head: %w", err)
	}
	commitID, treeID, _ := strings.Cut(strings.TrimSuffix(string(read), "\n"), " ")
	at, err := ParseCommitID(commitID)
	if err != nil {
		return Locating{}, fmt.Errorf("git gave no commit of the branch head: %w", err)
	}
	tree, err := ParseTree(treeID)
	if err != nil {
		return Locating{}, fmt.Errorf("git gave no tree of the branch head: %w", err)
	}
	locating := Locating{Saw: Kept{Tree: tree}}
	switch p := places.(type) {
	case Unplaced:
	case Placed:
		diff, err := diffTo(at)
		if err != nil {
			return Locating{}, fmt.Errorf("cannot diff the change: %w", err)
		}
		log, err := commitsTo(at)
		if err != nil {
			return Locating{}, fmt.Errorf("cannot list the commits of the change: %w", err)
		}
		lines, err := parseLines(string(diff))
		if err != nil {
			return Locating{}, err
		}
		extent := Extent{Lines: lines}
		for line := range strings.Lines(string(log)) {
			hash, _, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
			commit, err := ParseCommitID(hash)
			if err != nil {
				return Locating{}, fmt.Errorf("the line %q of git log names no commit: %w", line, err)
			}
			extent.Commits = append(extent.Commits, commit)
		}
		locating.Outside = extent.Judge(p)
	}
	return locating, nil
}
