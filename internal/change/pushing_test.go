//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestParsePushing(t *testing.T) {
	tests := []struct {
		name string
		push GitRun
		want Pushing
	}{
		{name: "when ParsePushing with a push that went well then returns that the ref was taken", push: GitSucceeded{Printed: "To ../r.git\n*\tc1:refs/aoni/telemetry/2026-12/a\t[new reference]\nDone\n"}, want: PushTaken{}},
		{name: "when ParsePushing with a ref of commits the clone does not have then returns that it moved", push: GitExited{Command: "push", Code: 1, Printed: "To ../r.git\n!\tc1:refs/aoni/telemetry/2026-12/a\t[rejected] (fetch first)\nDone\n"}, want: RefMoved{}},
		{name: "when ParsePushing with a ref of other commits then returns that it moved", push: GitExited{Command: "push", Code: 1, Printed: "To ../r.git\n!\tc1:refs/aoni/telemetry/2026-12/a\t[rejected] (non-fast-forward)\nDone\n"}, want: RefMoved{}},
		{name: "when ParsePushing with a ref at no commit then returns that it moved", push: GitExited{Command: "push", Code: 1, Printed: "To ../r.git\n!\tc1:refs/aoni/telemetry/2026-12/a\t[rejected] (needs force)\nDone\n"}, want: RefMoved{}},
		{name: "when ParsePushing with a remote that refuses then returns that the push failed with why the remote refused", push: GitExited{Command: "push", Code: 1, Printed: "To ../r.git\n!\tc1:refs/aoni/telemetry/2026-12/a\t[remote rejected] (pre-receive hook declined)\nDone\n", Told: "no telemetry here"}, want: PushFailed{Err: errors.New("git push: exit status 1: no telemetry here: [remote rejected] (pre-receive hook declined)")}},
		{name: "when ParsePushing with no word on any ref then returns that the push failed", push: GitExited{Command: "push", Code: 128, Told: "fatal: no such remote"}, want: PushFailed{Err: errors.New("git push: exit status 128: fatal: no such remote")}},
		{name: "when ParsePushing with no answer then returns that the push failed", push: GitUnfinished{Err: errors.New("no answer within 10s")}, want: PushFailed{Err: errors.New("no answer within 10s")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParsePushing(tt.push); fmt.Sprintln(reflect.TypeOf(got), got) != fmt.Sprintln(reflect.TypeOf(tt.want), tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
