package change

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type Extent struct {
	Tree    Tree
	Lines   Lines
	Commits []CommitID
}

func ParseExtent(headCommit func() ([]byte, error), diffTo func(CommitID) ([]byte, error), commitsTo func(CommitID) ([]byte, error)) (Extent, error) {
	read, err := headCommit()
	if err != nil {
		return Extent{}, fmt.Errorf("cannot read the tree of the branch head: %w", err)
	}
	commitID, treeID, _ := strings.Cut(strings.TrimSuffix(string(read), "\n"), " ")
	at, err := ParseCommitID(commitID)
	if err != nil {
		return Extent{}, fmt.Errorf("git gave no commit of the branch head: %w", err)
	}
	tree, err := ParseTree(treeID)
	if err != nil {
		return Extent{}, fmt.Errorf("git gave no tree of the branch head: %w", err)
	}
	diff, err := diffTo(at)
	if err != nil {
		return Extent{}, fmt.Errorf("cannot diff the change: %w", err)
	}
	log, err := commitsTo(at)
	if err != nil {
		return Extent{}, fmt.Errorf("cannot list the commits of the change: %w", err)
	}
	lines, err := parseLines(string(diff))
	if err != nil {
		return Extent{}, err
	}
	extent := Extent{Tree: tree, Lines: lines}
	for line := range strings.Lines(string(log)) {
		hash, _, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		commit, err := ParseCommitID(hash)
		if err != nil {
			return Extent{}, fmt.Errorf("the line %q of git log names no commit: %w", line, err)
		}
		extent.Commits = append(extent.Commits, commit)
	}
	return extent, nil
}

func (e Extent) Judge(placed Placed) Violations {
	var violations Violations
	for _, judged := range placed.judged {
		where := order{finding: judged.finding, stage: stageOutside}
		for _, s := range judged.places {
			inside := false
			switch p := s.place.(type) {
			case FileLine:
				_, inside = e.Lines[p]
			case Commit:
				inside = slices.ContainsFunc(e.Commits, func(commit CommitID) bool {
					return strings.HasPrefix(string(commit), string(p.Sha))
				})
			}
			if inside {
				continue
			}
			shown, err := json.Marshal(s.place)
			if err != nil {
				violations = append(violations, violation{order: where, err: fmt.Errorf("findings[%d].%s[%d] cannot be shown: %w", judged.finding, judged.field, s.index, err)})
				continue
			}
			violations = append(violations, violation{order: where, err: fmt.Errorf("findings[%d].%s[%d] %s is outside the change, which is the lines the diff from the commit the branch was created from to its head adds or removes, and the commits the branch stacked since; a must finding is placed in the change, or names in caused_by the places of the change that cause it", judged.finding, judged.field, s.index, shown)})
		}
	}
	return violations
}
