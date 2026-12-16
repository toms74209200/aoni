package change

import (
	"fmt"
	"strings"
)

type KeptRefs string

type Commits struct {
	To   Hash
	From Hash
}

func ParseCommits(between Interdiff, created Known, headCommit func() (string, error), kept func() (KeptRefs, error)) (Commits, error) {
	listing, err := kept()
	if err != nil {
		return Commits{}, fmt.Errorf("cannot list the refs of aoni that keep the trees of the change: %w", err)
	}
	keeping := map[Tree]Hash{}
	for line := range strings.Lines(string(listing)) {
		object, id, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		commit, commitErr := ParseCommitID(object)
		tree, treeErr := ParseTree(id)
		if commitErr != nil || treeErr != nil {
			return Commits{}, fmt.Errorf("git gave no commit and tree of a ref of aoni in %q", line)
		}
		keeping[tree] = Hash(commit)
	}
	commitOf := func(saw Saw, unkept func() (Hash, error)) (Hash, error) {
		switch s := saw.(type) {
		case Kept:
			commit, found := keeping[s.Tree]
			if !found {
				return "", fmt.Errorf("no ref of aoni keeps a commit of the tree %s of the change", s.Tree)
			}
			return commit, nil
		case Unkept:
			return unkept()
		}
		return "", fmt.Errorf("the end of the change is seen in no way: %v", saw)
	}
	to, err := commitOf(between.To, func() (Hash, error) {
		id, err := headCommit()
		if err != nil {
			return "", fmt.Errorf("cannot read the commit of the branch head: %w", err)
		}
		commit, err := ParseCommitID(id)
		if err != nil {
			return "", fmt.Errorf("git gave no commit of the branch head: %w", err)
		}
		return Hash(commit), nil
	})
	if err != nil {
		return Commits{}, err
	}
	from, err := commitOf(between.From, func() (Hash, error) {
		return created.Start, nil
	})
	if err != nil {
		return Commits{}, err
	}
	return Commits{To: to, From: from}, nil
}
