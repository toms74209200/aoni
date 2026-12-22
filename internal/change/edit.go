package change

import (
	"fmt"
	"strings"
)

type EditPass struct {
	Tree Tree `json:"tree"`
}

type EditFailure struct {
	Tree   Tree   `json:"tree"`
	Report string `json:"report"`
}

type EditMisbehavior struct {
	Tree   Tree   `json:"tree"`
	Report string `json:"report"`
}

//sumtype:decl
type Edit interface{ edit() }

type Unedited struct{}

type Refailed struct {
	Report string
}

type Remisbehaved struct {
	Report string
}

type Edited struct {
	Tree    Tree
	Changed string
}

func (Unedited) edit()     {}
func (Refailed) edit()     {}
func (Remisbehaved) edit() {}
func (Edited) edit()       {}

func ParseEdit(workingTree func() (string, error), passed func() LedgerRead, failed func() LedgerRead, misbehaved func() LedgerRead, headTree func() ([]byte, error), changedSince func(Tree, Tree) ([]byte, error)) (Edit, error) {
	hash, err := workingTree()
	if err != nil {
		return nil, fmt.Errorf("cannot compute the hash of the working tree: %w", err)
	}
	working, err := ParseTree(hash)
	if err != nil {
		return nil, fmt.Errorf("git gave no hash of the working tree: %w", err)
	}
	reported := []struct {
		what  string
		read  func() LedgerRead
		again func(string) Edit
	}{
		{what: "failed edit check", read: failed, again: func(report string) Edit { return Refailed{Report: report} }},
		{what: "misbehaving edit check", read: misbehaved, again: func(report string) Edit { return Remisbehaved{Report: report} }},
	}
	for _, r := range reported {
		switch f := r.read().(type) {
		case Present:
			var id, report string
			if err := parseTargets(r.what, f.Content, map[string]field{"tree": text(&id), "report": text(&report)}); err != nil {
				return nil, err
			}
			tree, err := ParseTree(id)
			if err != nil {
				return nil, fmt.Errorf("the \"tree\" of the %s: %w", r.what, err)
			}
			if tree == working {
				return r.again(report), nil
			}
		case Unreadable:
			return nil, fmt.Errorf("cannot read the %s from the ledger: %w", r.what, f.Err)
		case Absent:
		}
	}
	since := func(base Tree) (Edit, error) {
		if base == working {
			return Unedited{}, nil
		}
		changed, err := changedSince(base, working)
		if err != nil {
			return nil, fmt.Errorf("cannot read what changed since the last edit check that passed: %w", err)
		}
		return Edited{Tree: working, Changed: string(changed)}, nil
	}
	switch p := passed().(type) {
	case Present:
		var id string
		if err := parseTargets("passed edit check", p.Content, map[string]field{"tree": text(&id)}); err != nil {
			return nil, err
		}
		tree, err := ParseTree(id)
		if err != nil {
			return nil, fmt.Errorf("the \"tree\" of the passed edit check: %w", err)
		}
		return since(tree)
	case Unreadable:
		return nil, fmt.Errorf("cannot read the passed edit check from the ledger: %w", p.Err)
	case Absent:
	}
	id, err := headTree()
	if err != nil {
		return nil, fmt.Errorf("cannot read the tree of the branch head: %w", err)
	}
	tree, err := ParseTree(strings.TrimSuffix(string(id), "\n"))
	if err != nil {
		return nil, fmt.Errorf("git gave no tree of the branch head: %w", err)
	}
	return since(tree)
}
