//go:build small

package change

import (
	"testing"
	"testing/quick"
)

func TestNext(t *testing.T) {
	t.Run("when Next with any branch then returns Scoping", func(t *testing.T) {
		property := func(branch string) bool {
			return Next(Branch(branch)) == State(Scoping{})
		}

		err := quick.Check(property, nil)

		if err != nil {
			t.Error(err)
		}
	})
}
