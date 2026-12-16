package change

import "fmt"

type Ends struct {
	Created Tree
	Head    Tree
}

func ParseEnds(created Known, treeOf func(Hash) (string, error), headTree func() (string, error)) (Ends, error) {
	start, err := treeOf(created.Start)
	if err != nil {
		return Ends{}, fmt.Errorf("cannot read the tree of the commit the branch was created from: %w", err)
	}
	from, err := ParseTree(start)
	if err != nil {
		return Ends{}, fmt.Errorf("git gave no tree of the commit the branch was created from: %w", err)
	}
	id, err := headTree()
	if err != nil {
		return Ends{}, fmt.Errorf("cannot read the tree of the branch head: %w", err)
	}
	head, err := ParseTree(id)
	if err != nil {
		return Ends{}, fmt.Errorf("git gave no tree of the branch head: %w", err)
	}
	return Ends{Created: from, Head: head}, nil
}
