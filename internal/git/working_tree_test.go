//go:build medium

package git

import (
	"os/exec"
	"testing"
)

func TestWorkingTree(t *testing.T) {
	tests := []struct {
		name      string
		arrange   *exec.Cmd
		inspect   *exec.Cmd
		want      string
		wantIndex string
		wantErr   bool
	}{
		{name: "when WorkingTree with a changed and an untracked file then returns their tree and leaves the index as it was", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second && printf 'z\n' > a.txt && printf 'd\n' > d.txt`), inspect: exec.Command("git", "status", "--porcelain"), want: "7409f9bc6e4466a07312c0cfeaa841fe7c7d912d", wantIndex: " M a.txt\n?? d.txt\n", wantErr: false},
		{name: "when WorkingTree with a staged change then returns the tree with it and leaves it staged", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && printf 'b\n' > b.txt && git add b.txt && git commit -q -m second && printf 'z\n' > a.txt && git add a.txt && printf 'd\n' > d.txt`), inspect: exec.Command("git", "status", "--porcelain"), want: "7409f9bc6e4466a07312c0cfeaa841fe7c7d912d", wantIndex: "M  a.txt\n?? d.txt\n", wantErr: false},
		{name: "when WorkingTree with a file changed to the same size at the time git recorded it and its index then returns the tree with the change", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && git config core.trustctime false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && touch -d @1700000000 a.txt && git add a.txt && git commit -q -m first && printf 'z\n' > a.txt && touch -d @1700000000 a.txt .git/index && printf 'd\n' > d.txt`), inspect: exec.Command("git", "status", "--porcelain"), want: "0bcae6b16c672b17e41d2a46c19ce0edde1d1498", wantIndex: " M a.txt\n?? d.txt\n", wantErr: false},
		{name: "when WorkingTree with an ignored untracked file then returns the tree without it", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && printf 'e.txt\n' > .git/info/exclude && printf 'e\n' > e.txt`), inspect: exec.Command("git", "status", "--porcelain"), want: "08585692ce06452da6f82ae66b90d98b55536fca", wantIndex: "", wantErr: false},
		{name: "when WorkingTree with a repository that has no index yet then returns the tree of its files", arrange: exec.Command("sh", "-c", `git init -q -b main && printf 'd\n' > d.txt`), inspect: exec.Command("git", "status", "--porcelain"), want: "abc366656a510a2a2f9f848d218d7dc5a7ee5ef7", wantIndex: "?? d.txt\n", wantErr: false},
		{name: "when WorkingTree with a directory outside a repository then returns an error", arrange: exec.Command("true"), inspect: exec.Command("true"), want: "", wantIndex: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := WorkingTree()

			status, inspectErr := tt.inspect.Output()
			if inspectErr != nil {
				t.Fatalf("inspect: %v", inspectErr)
			}
			if (err != nil) != tt.wantErr {
				t.Errorf("WorkingTree() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("WorkingTree() = %q, want %q", got, tt.want)
			}
			if string(status) != tt.wantIndex {
				t.Errorf("WorkingTree() left the status %q, want %q", status, tt.wantIndex)
			}
		})
	}
}
