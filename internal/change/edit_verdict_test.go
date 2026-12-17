//go:build small

package change

import (
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseEditVerdictProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseEditVerdict with a passed outcome then returns 0 entering the tree as passed", property: func(id [20]byte) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			got, err := ParseEditVerdict(tree, Passed{})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 0, Cause: nil, Entry: EditPass{Tree: tree}})
		}},
		{name: "when ParseEditVerdict with a failed outcome then returns 1 with its error entering the tree as failed with its report", property: func(id [20]byte, report string) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			got, err := ParseEditVerdict(tree, Failed{Err: cause})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 1, Cause: cause, Entry: EditFailure{Tree: tree, Report: report}})
		}},
		{name: "when ParseEditVerdict with a misbehaved outcome then returns 2 with its error entering the tree as misbehaving with its report", property: func(id [20]byte, report string) bool {
			tree := Tree(hex.EncodeToString(id[:]))
			cause := errors.New(report)
			got, err := ParseEditVerdict(tree, Misbehaved{Err: cause})
			return err == nil && reflect.DeepEqual(got, EditVerdict{Code: 2, Cause: cause, Entry: EditMisbehavior{Tree: tree, Report: report}})
		}},
		{name: "when ParseEditVerdict with an outcome of no known case then returns an error", property: func(id [20]byte) bool {
			_, err := ParseEditVerdict(Tree(hex.EncodeToString(id[:])), nil)
			return fmt.Sprint(err) == "the edit checks came to no outcome: <nil>"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := quick.Check(tt.property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
