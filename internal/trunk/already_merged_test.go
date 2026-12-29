//go:build medium

package trunk

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/toms74209200/aoni/internal/change"
)

func TestAlreadyMerged(t *testing.T) {
	tests := []struct {
		name      string
		arrange   *exec.Cmd
		bin       string
		path      string
		branch    string
		created   change.Known
		pr        change.PR
		want      change.Decision
		wantErr   string
		calls     string
		wantCalls string
	}{
		{name: "when AlreadyMerged with a merged pull request from the push remote over HTTPS then returns Merged", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/owner/name.git && git config branch.feature.pushRemote origin && mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'echo '\''[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"owner"},"headRepository":{"name":"name"},"createdAt":"2023-11-14T22:13:20Z"}]'\''' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: change.Settled{State: change.Merged{By: change.ApprovedByHuman{}}}, wantErr: `<nil>`, calls: "gh-calls", wantCalls: "pr list --head feature --state all --json state,isCrossRepository,headRepositoryOwner,headRepository,createdAt\n"},
		{name: "when AlreadyMerged with a merged pull request from the default push remote over SSH then returns Merged", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin git@github.com:owner/name.git && git config remote.pushDefault origin && mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'echo '\''[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"owner"},"headRepository":{"name":"name"},"createdAt":"2023-11-14T22:13:20Z"}]'\''' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: change.Settled{State: change.Merged{By: change.ApprovedByHuman{}}}, wantErr: `<nil>`, calls: "gh-calls", wantCalls: "pr list --head feature --state all --json state,isCrossRepository,headRepositoryOwner,headRepository,createdAt\n"},
		{name: "when AlreadyMerged with a merged pull request from the push URL apart from the fetch URL then returns Merged", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/fetch/only.git && git remote set-url --push origin https://github.com/owner/name.git && git config branch.feature.pushRemote origin && mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'echo '\''[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"owner"},"headRepository":{"name":"name"},"createdAt":"2023-11-14T22:13:20Z"}]'\''' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: change.Settled{State: change.Merged{By: change.ApprovedByHuman{}}}, wantErr: `<nil>`, calls: "gh-calls", wantCalls: "pr list --head feature --state all --json state,isCrossRepository,headRepositoryOwner,headRepository,createdAt\n"},
		{name: "when AlreadyMerged with no push remote and a merged pull request not from a fork then returns Merged", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/other/name.git && mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'echo '\''[{"state":"MERGED","isCrossRepository":false,"headRepositoryOwner":{"login":"owner"},"headRepository":{"name":"name"},"createdAt":"2023-11-14T22:13:20Z"}]'\''' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: change.Settled{State: change.Merged{By: change.ApprovedByHuman{}}}, wantErr: `<nil>`, calls: "gh-calls", wantCalls: "pr list --head feature --state all --json state,isCrossRepository,headRepositoryOwner,headRepository,createdAt\n"},
		{name: "when AlreadyMerged with no push remote and a merged pull request from a fork then returns the PR it was given untold", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/owner/name.git && mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'echo '\''[{"state":"MERGED","isCrossRepository":true,"headRepositoryOwner":{"login":"owner"},"headRepository":{"name":"name"},"createdAt":"2023-11-14T22:13:20Z"}]'\''' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: change.Untold{PR: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}}, wantErr: `<nil>`, calls: "gh-calls", wantCalls: "pr list --head feature --state all --json state,isCrossRepository,headRepositoryOwner,headRepository,createdAt\n"},
		{name: "when AlreadyMerged with no pull request then returns the PR it was given untold", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'echo '\''[]'\''' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: change.Untold{PR: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}}, wantErr: `<nil>`, calls: "gh-calls", wantCalls: "pr list --head feature --state all --json state,isCrossRepository,headRepositoryOwner,headRepository,createdAt\n"},
		{name: "when AlreadyMerged with a push remote that names no repository then returns an error without asking gh", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && git remote add origin https://github.com/ && git config branch.feature.pushRemote origin && mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'echo '\''[]'\''' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: nil, wantErr: `the push URL "https://github.com/" of the remote "origin" names no repository: its path gives no owner or no name`, calls: "gh-calls", wantCalls: ""},
		{name: "when AlreadyMerged with a directory outside a repository then returns an error without asking gh", arrange: exec.Command("sh", "-c", `mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'echo '\''[]'\''' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: nil, wantErr: `cannot read from git the repository the branch "feature" is pushed to: exit status 128`, calls: "gh-calls", wantCalls: ""},
		{name: "when AlreadyMerged with a failing gh then returns an error", arrange: exec.Command("sh", "-c", `git init -q -b main && git config user.name aoni && git config user.email aoni@example.com && git config commit.gpgsign false && export GIT_AUTHOR_DATE='1700000000 +0000' GIT_COMMITTER_DATE='1700000000 +0000' && printf 'a\n' > a.txt && git add a.txt && git commit -q -m first && git switch -q -c feature && mkdir bin && printf '%s\n' '#!/bin/sh' 'echo "$*" >> gh-calls' 'exit 1' > bin/gh && chmod +x bin/gh`), bin: "bin", path: "PATH", branch: "feature", created: change.Known{At: 1700000000}, pr: change.PR{Approval: change.Approval{By: change.ApprovedByHuman{}}, Action: change.OpenPR{}}, want: nil, wantErr: `cannot read the pull request of the branch "feature" from gh: exit status 1`, calls: "gh-calls", wantCalls: "pr list --head feature --state all --json state,isCrossRepository,headRepositoryOwner,headRepository,createdAt\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if out, err := tt.arrange.CombinedOutput(); err != nil {
				t.Fatalf("arrange: %v: %s", err, out)
			}
			if err := os.WriteFile(tt.calls, nil, os.ModePerm); err != nil {
				t.Fatal(err)
			}
			t.Setenv(tt.path, filepath.Join(dir, tt.bin)+string(os.PathListSeparator)+os.Getenv(tt.path))

			got, err := AlreadyMerged(tt.branch, tt.created, tt.pr)

			if fmt.Sprint(err) != tt.wantErr {
				t.Errorf("AlreadyMerged() error = %v, want %s", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AlreadyMerged() = %#v, want %#v", got, tt.want)
			}
			calls, err := os.ReadFile(tt.calls)
			if err != nil {
				t.Fatal(err)
			}
			if string(calls) != tt.wantCalls {
				t.Errorf("gh was asked %q, want %q", calls, tt.wantCalls)
			}
		})
	}
}
