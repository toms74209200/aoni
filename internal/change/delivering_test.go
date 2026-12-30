//go:build small

package change

import (
	"errors"
	"fmt"
	"iter"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestParseDelivering(t *testing.T) {
	type answer struct {
		Told string
		Err  error
	}
	type listing struct{}
	type reading struct{ Whose Whose }
	type locking struct{}
	type committing struct{}
	type sending struct{ Refspec string }
	type noting struct{ Updates string }
	type releasing struct{}
	tests := []struct {
		name       string
		remote     string
		since      Instant
		at         time.Time
		writer     string
		lists      []answer
		recorded   []Event
		readErrs   map[Whose]error
		holding    Holding
		built      string
		commitErr  error
		failed     map[string]GitRun
		noteErr    error
		releaseErr error
		want       Delivering
		wantSteps  []any
	}{
		{name: "when ParseDelivering with the last event sent already then returns nothing new asking no more", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n"}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, want: NothingNew{}, wantSteps: []any{listing{}, reading{LatestEvent{}}}},
		{name: "when ParseDelivering with nothing recorded then returns nothing new making no commit", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {}}, want: NothingNew{}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, releasing{}}},
		{name: "when ParseDelivering with nothing sent then returns delivered with the new ref noted before the lock is released", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, built: "cccccccccccccccccccccccccccccccccccccccc\n", want: Delivered{}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/w"}, noting{"update refs/aoni/sent/origin/2026-12/w cccccccccccccccccccccccccccccccccccccccc\n"}, releasing{}}},
		{name: "when ParseDelivering with a new record after a sending then returns delivered on the ref of that sending", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n"}, {Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n"}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}, {ID: "B", What: CheckRun{Started: 2, End: ShellExited{}}}}, built: "cccccccccccccccccccccccccccccccccccccccc\n", want: Delivered{}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/old"}, noting{"update refs/aoni/sent/origin/2026-12/old cccccccccccccccccccccccccccccccccccccccc\n"}, releasing{}}},
		{name: "when ParseDelivering with an earlier day than the last sending then returns delivered though the last event is there", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.001Z\",\"through\":\"A\"}]\n\x00\n"}, {Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.001Z\",\"through\":\"A\"}]\n\x00\n"}}, recorded: []Event{{ID: "A", What: CheckRun{End: ShellExited{}}}}, built: "cccccccccccccccccccccccccccccccccccccccc\n", want: Delivered{}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/old"}, noting{"update refs/aoni/sent/origin/2026-12/old cccccccccccccccccccccccccccccccccccccccc\n"}, releasing{}}},
		{name: "when ParseDelivering with a record another sent while this one waited for the lock then returns nothing new making no commit", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n"}, {Told: "refs/aoni/sent/origin/2026-12/old\nbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\nAdd 29/0002.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"B\"}]\n\x00\n"}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}, {ID: "B", What: CheckRun{Started: 2, End: ShellExited{}}}}, want: NothingNew{}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, releasing{}}},
		{name: "when ParseDelivering with a ref somebody wrote then returns delivered on a new ref noted in the place of the other", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n"}, {Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n"}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}, {ID: "B", What: CheckRun{Started: 2, End: ShellExited{}}}}, built: "cccccccccccccccccccccccccccccccccccccccc\n", failed: map[string]GitRun{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/old": GitExited{Code: 1, Printed: "!\tcccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/old\t[rejected] (fetch first)\n"}}, want: Delivered{}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/old"}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/w"}, noting{"update refs/aoni/sent/origin/2026-12/w cccccccccccccccccccccccccccccccccccccccc\ndelete refs/aoni/sent/origin/2026-12/old\n"}, releasing{}}},
		{name: "when ParseDelivering with each ref written by somebody then returns the failure noting nothing", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, built: "cccccccccccccccccccccccccccccccccccccccc\n", failed: map[string]GitRun{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/w": GitExited{Code: 1, Printed: "!\tcccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/w\t[rejected] (fetch first)\n"}}, want: DeliveryFailed{Err: errors.New("somebody wrote each ref of telemetry it was sent to")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/w"}, releasing{}}},
		{name: "when ParseDelivering with a remote that refuses then returns the refusal trying no other ref", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n"}, {Told: "refs/aoni/sent/origin/2026-12/old\naaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\nAdd 29/0001.jsonl\n\n[{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n"}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}, {ID: "B", What: CheckRun{Started: 2, End: ShellExited{}}}}, built: "cccccccccccccccccccccccccccccccccccccccc\n", failed: map[string]GitRun{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/old": GitUnfinished{Err: errors.New("no route")}}, want: DeliveryFailed{Err: errors.New("no route")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/old"}, releasing{}}},
		{name: "when ParseDelivering with a last sending that cannot be listed then returns the failure alone", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{Err: errors.New("exit status 128")}}, want: DeliveryFailed{Err: errors.New("cannot read from git what was sent last: exit status 128")}, wantSteps: []any{listing{}}},
		{name: "when ParseDelivering with a ref of no sending then returns the failure alone", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{Told: "refs/aoni/sent/origin/2026-12/old\n\x00\n"}}, want: DeliveryFailed{Err: errors.New("the ref refs/aoni/sent/origin/2026-12/old holds no sending of aoni: \"\" is not a hex object id of 40 or 64 digits\nunexpected EOF\nunexpected end of JSON input")}, wantSteps: []any{listing{}}},
		{name: "when ParseDelivering with a last event that cannot be read then returns the failure taking no lock", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}}, readErrs: map[Whose]error{LatestEvent{}: errors.New("disk failure")}, want: DeliveryFailed{Err: errors.New("cannot read the telemetry: disk failure")}, wantSteps: []any{listing{}, reading{LatestEvent{}}}},
		{name: "when ParseDelivering with a lock that cannot be held then returns the failure reading no more", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, holding: Unheld{Err: errors.New("no answer within 10s")}, want: DeliveryFailed{Err: errors.New("no answer within 10s")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}}},
		{name: "when ParseDelivering with a last sending that cannot be listed under the lock then returns the failure releasing it", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {Err: errors.New("exit status 128")}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, want: DeliveryFailed{Err: errors.New("cannot read from git what was sent last: exit status 128")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, releasing{}}},
		{name: "when ParseDelivering with a log that cannot be read whole then returns the failure releasing the lock", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, readErrs: map[Whose]error{EveryChange{}: errors.New("disk failure")}, want: DeliveryFailed{Err: errors.New("cannot read the telemetry: disk failure")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, releasing{}}},
		{name: "when ParseDelivering with a git that makes no commit then returns the failure sending nothing", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, commitErr: errors.New("disk full"), want: DeliveryFailed{Err: errors.New("git made no commit of the telemetry: disk full")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, releasing{}}},
		{name: "when ParseDelivering with a git that tells no commit then returns the failure sending nothing", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, built: "x\n", want: DeliveryFailed{Err: errors.New("git told no commit of the telemetry: \"x\" is not a hex object id of 40 or 64 digits")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, releasing{}}},
		{name: "when ParseDelivering with a sending that cannot be noted then returns the failure", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, built: "cccccccccccccccccccccccccccccccccccccccc\n", noteErr: errors.New("disk full"), want: DeliveryFailed{Err: errors.New("the remote took the telemetry, but this clone cannot note it: disk full")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/w"}, noting{"update refs/aoni/sent/origin/2026-12/w cccccccccccccccccccccccccccccccccccccccc\n"}, releasing{}}},
		{name: "when ParseDelivering with a lock that cannot be released then returns the failure", remote: "origin", at: time.Unix(1798506123, 0), writer: "w", lists: []answer{{}, {}}, recorded: []Event{{ID: "A", What: CheckRun{Started: 1, End: ShellExited{}}}}, built: "cccccccccccccccccccccccccccccccccccccccc\n", releaseErr: errors.New("bad file descriptor"), want: DeliveryFailed{Err: errors.New("bad file descriptor")}, wantSteps: []any{listing{}, reading{LatestEvent{}}, locking{}, listing{}, reading{EveryChange{}}, committing{}, sending{"cccccccccccccccccccccccccccccccccccccccc:refs/aoni/telemetry/2026-12/w"}, noting{"update refs/aoni/sent/origin/2026-12/w cccccccccccccccccccccccccccccccccccccccc\n"}, releasing{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps := []any{}
			answers, stop := iter.Pull(slices.Values(tt.lists))
			defer stop()
			list := func() ([]byte, error) {
				steps = append(steps, listing{})
				answer, _ := answers()
				return []byte(answer.Told), answer.Err
			}
			read := func(whose Whose) ([]Event, error) {
				steps = append(steps, reading{whose})
				events := tt.recorded
				switch whose.(type) {
				case LatestEvent:
					for _, last := range tt.recorded {
						events = []Event{last}
					}
				case EveryChange, CourseOf:
				}
				return events, tt.readErrs[whose]
			}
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
			commit := func(string) ([]byte, error) {
				steps = append(steps, committing{})
				return []byte(tt.built), tt.commitErr
			}
			send := func(refspec string) GitRun {
				steps = append(steps, sending{refspec})
				if failed, fails := tt.failed[refspec]; fails {
					return failed
				}
				return GitSucceeded{}
			}
			note := func(updates string) error {
				steps = append(steps, noting{updates})
				return tt.noteErr
			}

			got := ParseDelivering(tt.remote, tt.since, tt.at, tt.writer, list, read, hold, commit, send, note)

			if fmt.Sprint(reflect.TypeOf(got), got) != fmt.Sprint(reflect.TypeOf(tt.want), tt.want) || !slices.Equal(steps, tt.wantSteps) {
				t.Errorf("got %T %v by %+v, want %T %v by %+v", got, got, steps, tt.want, tt.want, tt.wantSteps)
			}
		})
	}
}
