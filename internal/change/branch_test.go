//go:build small

package change

import "testing"

func TestParseBranch(t *testing.T) {
	tests := []struct {
		name    string
		output  []byte
		want    Branch
		wantErr bool
	}{
		{name: "when ParseBranch with a name ending in a newline then returns the name", output: []byte("add-greeting\n"), want: "add-greeting"},
		{name: "when ParseBranch with a name without a newline then returns the name", output: []byte("add-greeting"), want: "add-greeting"},
		{name: "when ParseBranch with an empty line then returns an error", output: []byte("\n"), wantErr: true},
		{name: "when ParseBranch with no output then returns an error", output: []byte{}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseBranch(tt.output)

			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("got %q, %v, want %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
