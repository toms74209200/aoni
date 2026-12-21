//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
	"time"
)

func TestParseWaitScale(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		set     bool
		want    WaitScale
		wantErr string
	}{
		{name: "when ParseWaitScale with the variable unset then returns 1", value: "", set: false, want: 1, wantErr: `<nil>`},
		{name: "when ParseWaitScale with 0.0001 then returns 0.0001", value: "0.0001", set: true, want: 0.0001, wantErr: `<nil>`},
		{name: "when ParseWaitScale with 2 then returns 2", value: "2", set: true, want: 2, wantErr: `<nil>`},
		{name: "when ParseWaitScale with the variable set empty then returns an error", value: "", set: true, want: 0, wantErr: `AONI_WAIT_SCALE is "", not a positive number`},
		{name: "when ParseWaitScale with a word then returns an error", value: "fast", set: true, want: 0, wantErr: `AONI_WAIT_SCALE is "fast", not a positive number`},
		{name: "when ParseWaitScale with 0 then returns an error", value: "0", set: true, want: 0, wantErr: `AONI_WAIT_SCALE is "0", not a positive number`},
		{name: "when ParseWaitScale with -1 then returns an error", value: "-1", set: true, want: 0, wantErr: `AONI_WAIT_SCALE is "-1", not a positive number`},
		{name: "when ParseWaitScale with NaN then returns an error", value: "NaN", set: true, want: 0, wantErr: `AONI_WAIT_SCALE is "NaN", not a positive number`},
		{name: "when ParseWaitScale with Inf then returns an error", value: "Inf", set: true, want: 0, wantErr: `AONI_WAIT_SCALE is "Inf", not a positive number`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseWaitScale(tt.value, tt.set)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("ParseWaitScale(%q, %v) = %v, %v, want %v, %s", tt.value, tt.set, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestCheckAwaitingStep(t *testing.T) {
	tests := []struct {
		name   string
		round  int
		jitter float64
		scale  WaitScale
		want   time.Duration
	}{
		{name: "when Step with the first round and no jitter then returns a sleep of half 30s", round: 1, jitter: 0, scale: 1, want: 15 * time.Second},
		{name: "when Step with the first round and the most jitter then returns a sleep of nearly 30s", round: 1, jitter: 0.999, scale: 1, want: 29985 * time.Millisecond},
		{name: "when Step with the second round and no jitter then returns a sleep of half 1m", round: 2, jitter: 0, scale: 1, want: 30 * time.Second},
		{name: "when Step with the fifth round and no jitter then returns a sleep of half 8m", round: 5, jitter: 0, scale: 1, want: 4 * time.Minute},
		{name: "when Step with the sixth round and no jitter then returns a sleep of half the cap of 10m", round: 6, jitter: 0, scale: 1, want: 5 * time.Minute},
		{name: "when Step with the hundredth round and the most jitter then returns a sleep within the cap of 10m", round: 100, jitter: 0.999, scale: 1, want: 599700 * time.Millisecond},
		{name: "when Step with the first round and a scale of 0.0001 then returns the sleep scaled", round: 1, jitter: 0, scale: 0.0001, want: 1500 * time.Microsecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(start int64, now int64) bool {
				awaited := MergeUnknown{}

				got := CheckAwaiting{For: awaited}.Step(Schedule{Scale: tt.scale, Limit: Unlimited{}, Start: time.UnixMilli(start)}, tt.round, tt.jitter, time.UnixMilli(now))

				return reflect.DeepEqual(got, Sleep{For: tt.want, Awaited: awaited})
			}

			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestTimeLimitClip(t *testing.T) {
	tests := []struct {
		name    string
		timeout time.Duration
		elapsed time.Duration
		sleep   time.Duration
		want    WaitStep
	}{
		{name: "when Clip with the sleep ending before the timeout then returns the sleep", timeout: time.Minute, elapsed: 0, sleep: 15 * time.Second, want: Sleep{For: 15 * time.Second, Awaited: MergeUnknown{}}},
		{name: "when Clip with the sleep ending at the timeout then returns the sleep", timeout: time.Minute, elapsed: 45 * time.Second, sleep: 15 * time.Second, want: Sleep{For: 15 * time.Second, Awaited: MergeUnknown{}}},
		{name: "when Clip with the sleep ending after the timeout then returns a sleep until the timeout", timeout: time.Minute, elapsed: 50 * time.Second, sleep: 15 * time.Second, want: Sleep{For: 10 * time.Second, Awaited: MergeUnknown{}}},
		{name: "when Clip with the timeout reached then returns Stop", timeout: time.Minute, elapsed: time.Minute, sleep: 15 * time.Second, want: Stop{}},
		{name: "when Clip with the timeout passed then returns Stop", timeout: time.Minute, elapsed: time.Hour, sleep: 15 * time.Second, want: Stop{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(start int64) bool {
				begun := time.UnixMilli(start)

				got := TimeLimit{After: tt.timeout}.Clip(begun, begun.Add(tt.elapsed), Sleep{For: tt.sleep, Awaited: MergeUnknown{}})

				return reflect.DeepEqual(got, tt.want)
			}

			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestUnlimitedClip(t *testing.T) {
	t.Run("when Clip without a limit with any time then returns the sleep", func(t *testing.T) {
		property := func(start int64, now int64, sleep int64) bool {
			want := Sleep{For: time.Duration(sleep), Awaited: MergeUnknown{}}

			got := Unlimited{}.Clip(time.UnixMilli(start), time.UnixMilli(now), want)

			return reflect.DeepEqual(got, want)
		}

		if err := quick.Check(property, nil); err != nil {
			t.Error(err)
		}
	})
}

func TestCheckAnsweredStep(t *testing.T) {
	t.Run("when Step with an answered check in any round then returns Stop", func(t *testing.T) {
		property := func(round int, jitter float64, scale float64, start int64, now int64) bool {
			got := CheckAnswered{}.Step(Schedule{Scale: WaitScale(scale), Limit: Unlimited{}, Start: time.UnixMilli(start)}, round, jitter, time.UnixMilli(now))

			return got == Stop{}
		}

		if err := quick.Check(property, nil); err != nil {
			t.Error(err)
		}
	})
}

func TestAwaits(t *testing.T) {
	approval := Approval{By: ApprovedByHuman{}}
	tests := []struct {
		name  string
		state State
		want  NextCheck
	}{
		{name: "when Awaits with a PR waiting for the checks then returns CheckAwaiting for them", state: PR{Approval: approval, Action: Wait{For: ChecksPending{First: "build", Rest: []WorkflowName{}}}}, want: CheckAwaiting{For: ChecksPending{First: "build", Rest: []WorkflowName{}}}},
		{name: "when Awaits with a PR waiting for reviewers then returns CheckAwaiting for them", state: PR{Approval: approval, Action: AwaitingReviewers{First: "alice", Rest: []string{}}}, want: CheckAwaiting{For: AwaitingReviewers{First: "alice", Rest: []string{}}}},
		{name: "when Awaits with a PR to open then returns CheckAnswered", state: PR{Approval: approval, Action: OpenPR{}}, want: CheckAnswered{}},
		{name: "when Awaits with a merged change then returns CheckAnswered", state: Merged{By: ApprovedByHuman{}}, want: CheckAnswered{}},
		{name: "when Awaits with a change in Editing then returns CheckAnswered", state: Editing{}, want: CheckAnswered{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Awaits(tt.state)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Awaits(%#v) = %#v, want %#v", tt.state, got, tt.want)
			}
		})
	}
}

func TestSleepString(t *testing.T) {
	tests := []struct {
		name  string
		sleep Sleep
		want  string
	}{
		{name: "when String with pending workflows then returns a line naming them and the interval", sleep: Sleep{For: 1500 * time.Microsecond, Awaited: ChecksPending{First: "build", Rest: []WorkflowName{"test"}}}, want: "waiting for the expected workflows that have not completed: build, test; checking again in 1.5ms"},
		{name: "when String with reviewers then returns a line naming them and the interval", sleep: Sleep{For: 90 * time.Second, Awaited: AwaitingReviewers{First: "alice", Rest: []string{"bob"}}}, want: "waiting for the reviewers who have not approved the head: alice, bob; checking again in 1m30s"},
		{name: "when String with an unknown mergeability then returns a line naming GitHub and the interval", sleep: Sleep{For: 15 * time.Second, Awaited: MergeUnknown{}}, want: "waiting for GitHub to find whether the pull request conflicts; checking again in 15s"},
		{name: "when String with a closed pull request then returns a line naming it and the interval", sleep: Sleep{For: 10 * time.Minute, Awaited: Reopening{Number: 4}}, want: "waiting for the pull request 4, closed without merge, to be reopened; checking again in 10m0s"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.sleep.String()

			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
