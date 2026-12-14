//go:build small

package change

import "testing"

func TestMarshalText(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  string
	}{
		{name: "when MarshalText with Scoping then returns its name", state: Scoping{}, want: "Scoping"},
		{name: "when MarshalText with Editing then returns its name", state: Editing{}, want: "Editing"},
		{name: "when MarshalText with Asking from Editing then returns its own name", state: Asking{From: Editing{}}, want: "Asking"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.state.MarshalText()

			if err != nil || string(got) != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  string
	}{
		{name: "when String with Scoping then returns its name", state: Scoping{}, want: "Scoping"},
		{name: "when String with Editing then returns its name", state: Editing{}, want: "Editing"},
		{name: "when String with Asking from Scoping then returns its own name", state: Asking{From: Scoping{}}, want: "Asking"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.state.String()

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
