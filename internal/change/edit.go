package change

import "fmt"

type EditPass struct {
	Tree Tree `json:"tree"`
}

type EditFailure struct {
	Tree   Tree   `json:"tree"`
	Report string `json:"report"`
}

//sumtype:decl
type Edit interface{ edit() }

type Unedited struct{}

type Refailed struct {
	Report string
}

type Edited struct {
	Changed string
}

func (Unedited) edit() {}
func (Refailed) edit() {}
func (Edited) edit()   {}

func ParseEdit(working Tree, passed LedgerRead, failed LedgerRead, headTree func() (string, error), changedSince func(Tree, Tree) (string, error)) (Edit, error) {
	switch f := failed.(type) {
	case Present:
		var id, report string
		if err := parseStrings("failed edit check", f.Content, map[string]*string{"tree": &id, "report": &report}); err != nil {
			return nil, err
		}
		tree, err := ParseTree(id)
		if err != nil {
			return nil, fmt.Errorf("the \"tree\" of the failed edit check: %w", err)
		}
		if tree == working {
			return Refailed{Report: report}, nil
		}
	case Unreadable:
		return nil, fmt.Errorf("cannot read the failed edit check from the ledger: %w", f.Err)
	case Absent:
	}
	since := func(base Tree) (Edit, error) {
		if base == working {
			return Unedited{}, nil
		}
		changed, err := changedSince(base, working)
		if err != nil {
			return nil, fmt.Errorf("cannot read what changed since the last edit check that passed: %w", err)
		}
		return Edited{Changed: changed}, nil
	}
	switch p := passed.(type) {
	case Present:
		var id string
		if err := parseStrings("passed edit check", p.Content, map[string]*string{"tree": &id}); err != nil {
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
	tree, err := ParseTree(id)
	if err != nil {
		return nil, fmt.Errorf("git gave no tree of the branch head: %w", err)
	}
	return since(tree)
}
