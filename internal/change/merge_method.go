package change

import (
	"encoding"
	"fmt"

	"github.com/BurntSushi/toml"
)

//sumtype:decl
type MergeMethod interface {
	encoding.TextMarshaler
	mergeMethod()
}

type MergeCommit struct{}

type SquashMerge struct{}

type RebaseMerge struct{}

func (MergeCommit) mergeMethod() {}
func (SquashMerge) mergeMethod() {}
func (RebaseMerge) mergeMethod() {}

func (MergeCommit) MarshalText() ([]byte, error) {
	return []byte("merge"), nil
}

func (SquashMerge) MarshalText() ([]byte, error) {
	return []byte("squash"), nil
}

func (RebaseMerge) MarshalText() ([]byte, error) {
	return []byte("rebase"), nil
}

func ParseMergeMethod(settings []byte) (MergeMethod, error) {
	var fields struct {
		Orchestrator struct {
			Merge string `toml:"merge"`
		} `toml:"orchestrator"`
	}
	fields.Orchestrator.Merge = "merge"
	if _, err := toml.Decode(string(settings), &fields); err != nil {
		return nil, fmt.Errorf(".shampoo/settings.toml is not TOML in the shape of the settings, with [orchestrator] a table and its merge a string: %w", err)
	}
	method, known := map[string]MergeMethod{"merge": MergeCommit{}, "squash": SquashMerge{}, "rebase": RebaseMerge{}}[fields.Orchestrator.Merge]
	if !known {
		return nil, fmt.Errorf("[orchestrator] merge %q of .shampoo/settings.toml is not merge, squash or rebase", fields.Orchestrator.Merge)
	}
	return method, nil
}
