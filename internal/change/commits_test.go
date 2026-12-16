//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseCommits(t *testing.T) {
	tests := []struct {
		name       string
		between    Interdiff
		created    Known
		headCommit func() (string, error)
		kept       func() (KeptRefs, error)
		want       Commits
		wantErr    string
	}{
		{name: "when ParseCommits with both ends unkept then returns the head and the creation", between: Interdiff{From: Unkept{}, To: Unkept{}}, created: Known{Start: Hash(strings.Repeat("a", 40))}, headCommit: func() (string, error) { return strings.Repeat("b", 40), nil }, kept: func() (KeptRefs, error) { return "", nil }, want: Commits{To: Hash(strings.Repeat("b", 40)), From: Hash(strings.Repeat("a", 40))}, wantErr: `<nil>`},
		{name: "when ParseCommits with both ends kept then returns the commits of the refs keeping their trees", between: Interdiff{From: Kept{Tree: Tree(strings.Repeat("1", 40))}, To: Kept{Tree: Tree(strings.Repeat("2", 40))}}, created: Known{Start: Hash(strings.Repeat("a", 40))}, kept: func() (KeptRefs, error) {
			return KeptRefs(strings.Repeat("c", 40) + " " + strings.Repeat("1", 40) + "\n" + strings.Repeat("d", 40) + " " + strings.Repeat("2", 40) + "\n"), nil
		}, want: Commits{To: Hash(strings.Repeat("d", 40)), From: Hash(strings.Repeat("c", 40))}, wantErr: `<nil>`},
		{name: "when ParseCommits with the start kept and the end unkept then returns the head and the kept commit", between: Interdiff{From: Kept{Tree: Tree(strings.Repeat("1", 40))}, To: Unkept{}}, created: Known{Start: Hash(strings.Repeat("a", 40))}, headCommit: func() (string, error) { return strings.Repeat("b", 40), nil }, kept: func() (KeptRefs, error) {
			return KeptRefs(strings.Repeat("c", 40) + " " + strings.Repeat("1", 40) + "\n"), nil
		}, want: Commits{To: Hash(strings.Repeat("b", 40)), From: Hash(strings.Repeat("c", 40))}, wantErr: `<nil>`},
		{name: "when ParseCommits with a kept tree no ref keeps then returns an error naming the tree", between: Interdiff{From: Unkept{}, To: Kept{Tree: Tree(strings.Repeat("2", 40))}}, created: Known{Start: Hash(strings.Repeat("a", 40))}, kept: func() (KeptRefs, error) {
			return KeptRefs(strings.Repeat("c", 40) + " " + strings.Repeat("1", 40) + "\n"), nil
		}, wantErr: `no ref of aoni keeps a commit of the tree 2222222222222222222222222222222222222222 of the change`},
		{name: "when ParseCommits with refs that cannot be listed then returns an error", between: Interdiff{From: Unkept{}, To: Unkept{}}, kept: func() (KeptRefs, error) { return "", errors.New("exit status 128") }, wantErr: `cannot list the refs of aoni that keep the trees of the change: exit status 128`},
		{name: "when ParseCommits with a ref listed without its tree then returns an error naming the line", between: Interdiff{From: Unkept{}, To: Unkept{}}, kept: func() (KeptRefs, error) { return KeptRefs(strings.Repeat("c", 40) + " \n"), nil }, wantErr: `git gave no commit and tree of a ref of aoni in "cccccccccccccccccccccccccccccccccccccccc \n"`},
		{name: "when ParseCommits with a ref listed with no commit then returns an error naming the line", between: Interdiff{From: Unkept{}, To: Unkept{}}, kept: func() (KeptRefs, error) { return KeptRefs("c " + strings.Repeat("1", 40)), nil }, wantErr: `git gave no commit and tree of a ref of aoni in "c 1111111111111111111111111111111111111111"`},
		{name: "when ParseCommits with no commit of the head then returns an error", between: Interdiff{From: Unkept{}, To: Unkept{}}, headCommit: func() (string, error) { return "", errors.New("no HEAD") }, kept: func() (KeptRefs, error) { return "", nil }, wantErr: `cannot read the commit of the branch head: no HEAD`},
		{name: "when ParseCommits with a commit of the head that is no object id then returns an error", between: Interdiff{From: Unkept{}, To: Unkept{}}, headCommit: func() (string, error) { return "h", nil }, kept: func() (KeptRefs, error) { return "", nil }, wantErr: `git gave no commit of the branch head: "h" is not a hex object id`},
		{name: "when ParseCommits with a start kept by no ref then returns an error naming the tree", between: Interdiff{From: Kept{Tree: Tree(strings.Repeat("1", 40))}, To: Unkept{}}, headCommit: func() (string, error) { return strings.Repeat("b", 40), nil }, kept: func() (KeptRefs, error) { return "", nil }, wantErr: `no ref of aoni keeps a commit of the tree 1111111111111111111111111111111111111111 of the change`},
		{name: "when ParseCommits with an end seen in no way then returns an error", between: Interdiff{From: Unkept{}}, kept: func() (KeptRefs, error) { return "", nil }, wantErr: `the end of the change is seen in no way: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCommits(tt.between, tt.created, tt.headCommit, tt.kept)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
