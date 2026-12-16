//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseEnds(t *testing.T) {
	tests := []struct {
		name     string
		created  Known
		treeOf   func(Hash) (string, error)
		headTree func() (string, error)
		want     Ends
		wantErr  string
	}{
		{name: "when ParseEnds with both trees read then returns the tree of the creation and of the head", created: Known{Start: "a"}, treeOf: func(start Hash) (string, error) { return strings.Repeat(string(start), 40), nil }, headTree: func() (string, error) { return strings.Repeat("b", 40), nil }, want: Ends{Created: Tree(strings.Repeat("a", 40)), Head: Tree(strings.Repeat("b", 40))}, wantErr: `<nil>`},
		{name: "when ParseEnds with no tree of the creation then returns an error", created: Known{Start: "a"}, treeOf: func(Hash) (string, error) { return "", errors.New("bad object") }, wantErr: `cannot read the tree of the commit the branch was created from: bad object`},
		{name: "when ParseEnds with a tree of the creation that is no object id then returns an error", created: Known{Start: "a"}, treeOf: func(Hash) (string, error) { return "t", nil }, wantErr: `git gave no tree of the commit the branch was created from: "t" is not a hex object id`},
		{name: "when ParseEnds with no tree of the head then returns an error", created: Known{Start: "a"}, treeOf: func(start Hash) (string, error) { return strings.Repeat(string(start), 40), nil }, headTree: func() (string, error) { return "", errors.New("no HEAD") }, wantErr: `cannot read the tree of the branch head: no HEAD`},
		{name: "when ParseEnds with a tree of the head that is no object id then returns an error", created: Known{Start: "a"}, treeOf: func(start Hash) (string, error) { return strings.Repeat(string(start), 40), nil }, headTree: func() (string, error) { return "t", nil }, wantErr: `git gave no tree of the branch head: "t" is not a hex object id`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEnds(tt.created, tt.treeOf, tt.headTree)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
