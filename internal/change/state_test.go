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
