//go:build small

package change

import (
	"errors"
	"fmt"
	"iter"
	"reflect"
	"slices"
	"testing"
)

func TestParseTaking(t *testing.T) {
	type answer struct {
		Told string
		Err  error
	}
	type locking struct{}
	type fetching struct{ Refspec string }
	type listing struct{}
	type taking struct{ Refspecs string }
	type releasing struct{}
	tests := []struct {
		name       string
		remote     string
		holding    Holding
		fetchErr   error
		lists      []answer
		took       GitRun
		releaseErr error
		want       Taking
		wantSteps  []any
	}{
		{name: "when ParseTaking with refs that went on then returns all taken before the lock is released", remote: "origin", lists: []answer{{Told: "refs/aoni/remotes/origin/2026-12/a commit c200000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\n"}, {Told: "refs/aoni/remotes/origin/2026-12/a commit c200000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/a commit c200000000000000000000000000000000000000\n"}}, took: GitSucceeded{}, want: AllTaken{}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, listing{}, taking{"refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n"}, listing{}, releasing{}}},
		{name: "when ParseTaking with a ref git refused then returns it untaken", remote: "origin", lists: []answer{{Told: "refs/aoni/remotes/origin/2026-12/a commit c200000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\n"}, {Told: "refs/aoni/remotes/origin/2026-12/a commit c200000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-12/a commit c100000000000000000000000000000000000000\n"}}, took: GitExited{Command: "fetch", Code: 1, Told: "! [rejected]"}, want: SomeUntaken{Refs: []string{"refs/aoni/telemetry/2026-12/a"}}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, listing{}, taking{"refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n"}, listing{}, releasing{}}},
		{name: "when ParseTaking with a git that failed to take then returns why", remote: "origin", lists: []answer{{Told: "refs/aoni/remotes/origin/2026-12/a commit c200000000000000000000000000000000000000\n"}}, took: GitExited{Command: "fetch", Code: 128, Told: "disk full"}, want: TakingFailed{Err: errors.New("git could not take what it fetched: git fetch: exit status 128: disk full")}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, listing{}, taking{"refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n"}, releasing{}}},
		{name: "when ParseTaking with a git that does not end its taking then returns why", remote: "origin", lists: []answer{{Told: "refs/aoni/remotes/origin/2026-12/a commit c200000000000000000000000000000000000000\n"}}, took: GitUnfinished{Err: errors.New("git fetch: signal: killed: ")}, want: TakingFailed{Err: errors.New("git could not take what it fetched: git fetch: signal: killed: ")}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, listing{}, taking{"refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n"}, releasing{}}},
		{name: "when ParseTaking with a lock that cannot be held then returns the failure fetching nothing", remote: "origin", holding: Unheld{Err: errors.New("no answer within 10m0s")}, want: TakingFailed{Err: errors.New("no answer within 10m0s")}, wantSteps: []any{locking{}}},
		{name: "when ParseTaking with a remote that does not answer then returns the failure taking nothing", remote: "origin", fetchErr: errors.New("no route"), want: TakingFailed{Err: errors.New("no route")}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, releasing{}}},
		{name: "when ParseTaking with refs that cannot be listed then returns the failure taking nothing", remote: "origin", lists: []answer{{Err: errors.New("exit status 128")}}, want: TakingFailed{Err: errors.New("cannot read from git what was received: exit status 128")}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, listing{}, releasing{}}},
		{name: "when ParseTaking with a ref at a commit of no object id then returns the failure taking nothing", remote: "origin", lists: []answer{{Told: "refs/aoni/telemetry/2026-12/a commit c1\n"}}, want: TakingFailed{Err: errors.New(`git told no commit of the ref refs/aoni/telemetry/2026-12/a: "c1" is not a hex object id of 40 or 64 digits`)}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, listing{}, releasing{}}},
		{name: "when ParseTaking with refs that cannot be listed again then returns the failure", remote: "origin", lists: []answer{{}, {Err: errors.New("exit status 128")}}, took: GitSucceeded{}, want: TakingFailed{Err: errors.New("cannot read from git what was received: exit status 128")}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, listing{}, taking{"refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n"}, listing{}, releasing{}}},
		{name: "when ParseTaking with a lock that cannot be released then returns the failure", remote: "origin", lists: []answer{{}, {}}, took: GitSucceeded{}, releaseErr: errors.New("bad file descriptor"), want: TakingFailed{Err: errors.New("bad file descriptor")}, wantSteps: []any{locking{}, fetching{"+refs/aoni/telemetry/*:refs/aoni/remotes/origin/*"}, listing{}, taking{"refs/aoni/remotes/origin/*:refs/aoni/telemetry/*\n"}, listing{}, releasing{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps := []any{}
			answers, stop := iter.Pull(slices.Values(tt.lists))
			defer stop()
			hold := func() Holding {
				steps = append(steps, locking{})
				if tt.holding != nil {
					return tt.holding
				}
				return Held{Release: func() error {
					steps = append(steps, releasing{})
					return tt.releaseErr
				}}
			}
			fetch := func(refspec string) error {
				steps = append(steps, fetching{refspec})
				return tt.fetchErr
			}
			list := func() ([]byte, error) {
				steps = append(steps, listing{})
				answer, _ := answers()
				return []byte(answer.Told), answer.Err
			}
			take := func(refspecs string) GitRun {
				steps = append(steps, taking{refspecs})
				return tt.took
			}

			got := ParseTaking(tt.remote, hold, fetch, list, take)

			if fmt.Sprint(reflect.TypeOf(got), got) != fmt.Sprint(reflect.TypeOf(tt.want), tt.want) || !slices.Equal(steps, tt.wantSteps) {
				t.Errorf("got %T %v by %+v, want %T %v by %+v", got, got, steps, tt.want, tt.want, tt.wantSteps)
			}
		})
	}
}
