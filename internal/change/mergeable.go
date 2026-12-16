package change

import "fmt"

//sumtype:decl
type Mergeability interface {
	mergeability()
}

type Mergeable struct{}

type Conflicting struct{}

type MergeUnknown struct{}

func (Mergeable) mergeability()    {}
func (Conflicting) mergeability()  {}
func (MergeUnknown) mergeability() {}

func ParseMergeable(mergeable string) (Mergeability, error) {
	switch mergeable {
	case "MERGEABLE":
		return Mergeable{}, nil
	case "CONFLICTING":
		return Conflicting{}, nil
	case "UNKNOWN":
		return MergeUnknown{}, nil
	}
	return nil, fmt.Errorf("%q is not whether a pull request can be merged", mergeable)
}
