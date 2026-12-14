//go:build small

package change

import (
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseExitProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseExit with the code 0 then returns Passed", property: func(output []byte) bool {
			return reflect.DeepEqual(ParseExit(Exited{Code: 0, Output: output}), Passed{})
		}},
		{name: "when ParseExit with the code 1 then returns Failed with the output", property: func(output []byte) bool {
			return reflect.DeepEqual(ParseExit(Exited{Code: 1, Output: output}), Failed{Output: output})
		}},
		{name: "when ParseExit with a code above 1 then returns Misbehaved with the code and the output", property: func(above uint16, output []byte) bool {
			code := 2 + int(above)
			return reflect.DeepEqual(ParseExit(Exited{Code: code, Output: output}), Misbehaved{Code: code, Output: output})
		}},
		{name: "when ParseExit with a code below 0 then returns Misbehaved with the code and the output", property: func(below uint16, output []byte) bool {
			code := -1 - int(below)
			return reflect.DeepEqual(ParseExit(Exited{Code: code, Output: output}), Misbehaved{Code: code, Output: output})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseExit(t *testing.T) {
	tests := []struct {
		name   string
		exited Exited
		want   Outcome
	}{
		{name: "when ParseExit with the code 0 then returns Passed", exited: Exited{Code: 0, Output: []byte("ok\n")}, want: Passed{}},
		{name: "when ParseExit with the code 1 then returns Failed with the output", exited: Exited{Code: 1, Output: []byte("found TODO\n")}, want: Failed{Output: []byte("found TODO\n")}},
		{name: "when ParseExit with the code 2 then returns Misbehaved with the code and the output", exited: Exited{Code: 2, Output: []byte("usage\n")}, want: Misbehaved{Code: 2, Output: []byte("usage\n")}},
		{name: "when ParseExit with the code 127 of a missing command then returns Misbehaved with the code and the output", exited: Exited{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}, want: Misbehaved{Code: 127, Output: []byte("sh: 1: scripts/lint.sh: not found\n")}},
		{name: "when ParseExit with the code -1 of a signal then returns Misbehaved with the code and the output", exited: Exited{Code: -1, Output: nil}, want: Misbehaved{Code: -1, Output: nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseExit(tt.exited)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
