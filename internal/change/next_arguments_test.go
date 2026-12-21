//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestParseNextArguments(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    NextArguments
		wantErr string
	}{
		{name: "when ParseNextArguments with no arguments then returns CheckOnce", args: []string{}, want: CheckOnce{}, wantErr: `<nil>`},
		{name: "when ParseNextArguments with --wait then returns CheckUntilSettled without a limit", args: []string{"--wait"}, want: CheckUntilSettled{Limit: Unlimited{}}, wantErr: `<nil>`},
		{name: "when ParseNextArguments with --wait and --timeout 1h30m then returns CheckUntilSettled within 1h30m", args: []string{"--wait", "--timeout", "1h30m"}, want: CheckUntilSettled{Limit: TimeLimit{After: 90 * time.Minute}}, wantErr: `<nil>`},
		{name: "when ParseNextArguments with --timeout before --wait then returns CheckUntilSettled within the timeout", args: []string{"--timeout", "30m", "--wait"}, want: CheckUntilSettled{Limit: TimeLimit{After: 30 * time.Minute}}, wantErr: `<nil>`},
		{name: "when ParseNextArguments with --wait and --timeout 1ns then returns CheckUntilSettled within 1ns", args: []string{"--wait", "--timeout", "1ns"}, want: CheckUntilSettled{Limit: TimeLimit{After: time.Nanosecond}}, wantErr: `<nil>`},
		{name: "when ParseNextArguments with a timeout Go does not read then returns an error", args: []string{"--wait", "--timeout", "soon"}, want: nil, wantErr: `usage: aoni next [--wait [--timeout <duration>]]: invalid value "soon" for flag -timeout: time: invalid duration "soon"`},
		{name: "when ParseNextArguments with a timeout without a unit then returns an error", args: []string{"--wait", "--timeout", "10"}, want: nil, wantErr: `usage: aoni next [--wait [--timeout <duration>]]: invalid value "10" for flag -timeout: time: missing unit in duration "10"`},
		{name: "when ParseNextArguments with a timeout of zero then returns an error", args: []string{"--wait", "--timeout", "0s"}, want: nil, wantErr: `usage: aoni next [--wait [--timeout <duration>]]: invalid value "0s" for flag -timeout: 0s is not longer than zero`},
		{name: "when ParseNextArguments with a negative timeout then returns an error", args: []string{"--wait", "--timeout", "-1m"}, want: nil, wantErr: `usage: aoni next [--wait [--timeout <duration>]]: invalid value "-1m" for flag -timeout: -1m is not longer than zero`},
		{name: "when ParseNextArguments with --timeout without a value then returns an error", args: []string{"--wait", "--timeout"}, want: nil, wantErr: `usage: aoni next [--wait [--timeout <duration>]]: flag needs an argument: -timeout`},
		{name: "when ParseNextArguments with --timeout without --wait then returns an error", args: []string{"--timeout", "1m"}, want: nil, wantErr: `usage: aoni next [--wait [--timeout <duration>]]: --timeout bounds --wait, and is given without it`},
		{name: "when ParseNextArguments with an argument then returns an error", args: []string{"now"}, want: nil, wantErr: `usage: aoni next [--wait [--timeout <duration>]]: aoni next takes no arguments`},
		{name: "when ParseNextArguments with an unknown flag then returns an error", args: []string{"--watch"}, want: nil, wantErr: `usage: aoni next [--wait [--timeout <duration>]]: flag provided but not defined: -watch`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseNextArguments(tt.args)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("ParseNextArguments(%q) = %#v, %v, want %#v, %s", tt.args, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
