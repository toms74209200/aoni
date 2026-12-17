//go:build medium

package git

import (
	"os/exec"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestDiff(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		created change.Hash
		tree    change.Tree
		want    string
		wantErr bool
	}{
		{name: "when Diff with a file changed since the start then returns its hunks with no context and the prefixes of both sides", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && git config diff.noprefix true && git config color.diff always && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first && printf '1\n3\n4\n' > a.txt && git commit -q -am second`), created: change.Hash("fabbc0f77389dcd4e82c48475e0a54ff565c2c30"), tree: "46e7c61259b5124a921b92a74c22358af4b41f64", want: "diff --git a/a.txt b/a.txt\nindex 1191247..9364ec4 100644\n--- a/a.txt\n+++ b/a.txt\n@@ -2 +2,2 @@\n-2\n+3\n+4\n", wantErr: false},
		{name: "when Diff with the tree of the start then returns nothing", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Hash("fabbc0f77389dcd4e82c48475e0a54ff565c2c30"), tree: "8cde2142f0b23c3c957883a73a3d3198426adc64", want: "", wantErr: false},
		{name: "when Diff with a start the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), created: change.Hash("eceb8538af2589857f645b02ec876f526766795d"), tree: "8cde2142f0b23c3c957883a73a3d3198426adc64", want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Diff(tt.created, tt.tree)

			if (err != nil) != tt.wantErr {
				t.Errorf("Diff() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Diff() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDiffFromTree(t *testing.T) {
	tests := []struct {
		name    string
		arrange *exec.Cmd
		from    change.Tree
		tree    change.Tree
		want    string
		wantErr bool
	}{
		{name: "when Diff with a tree to start from and a file changed since then returns its hunks with no context and the prefixes of both sides", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && git config diff.noprefix true && git config color.diff always && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first && printf '1\n3\n4\n' > a.txt && git commit -q -am second`), from: "8cde2142f0b23c3c957883a73a3d3198426adc64", tree: "46e7c61259b5124a921b92a74c22358af4b41f64", want: "diff --git a/a.txt b/a.txt\nindex 1191247..9364ec4 100644\n--- a/a.txt\n+++ b/a.txt\n@@ -2 +2,2 @@\n-2\n+3\n+4\n", wantErr: false},
		{name: "when Diff with the same tree on both sides then returns nothing", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), from: "8cde2142f0b23c3c957883a73a3d3198426adc64", tree: "8cde2142f0b23c3c957883a73a3d3198426adc64", want: "", wantErr: false},
		{name: "when Diff with a tree to start from the repository lacks then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf '1\n2\n' > a.txt && git add a.txt && git commit -q -m first`), from: "46e7c61259b5124a921b92a74c22358af4b41f64", tree: "8cde2142f0b23c3c957883a73a3d3198426adc64", want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}

			got, err := Diff(tt.from, tt.tree)

			if (err != nil) != tt.wantErr {
				t.Errorf("Diff() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Diff() = %q, want %q", got, tt.want)
			}
		})
	}
}
