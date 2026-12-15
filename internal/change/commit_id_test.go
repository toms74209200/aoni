//go:build small

package change

import (
	"encoding/hex"
	"fmt"
	"testing"
	"testing/quick"
)

func TestParseCommitIDProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseCommitID with a SHA-1 object id then returns it", property: func(id [20]byte) bool {
			want := hex.EncodeToString(id[:])
			got, err := ParseCommitID(want)
			return err == nil && string(got) == want
		}},
		{name: "when ParseCommitID with a SHA-256 object id then returns it", property: func(id [32]byte) bool {
			want := hex.EncodeToString(id[:])
			got, err := ParseCommitID(want)
			return err == nil && string(got) == want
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

func TestParseCommitID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		want    CommitID
		wantErr string
	}{
		{name: "when ParseCommitID with 40 hex digits then returns them", id: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", want: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", wantErr: `<nil>`},
		{name: "when ParseCommitID with 64 hex digits then returns them", id: "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321", want: "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321", wantErr: `<nil>`},
		{name: "when ParseCommitID with nothing then returns an error", id: "", wantErr: `"" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseCommitID with 39 hex digits then returns an error", id: "4b825dc642cb6eb9a060e54bf8d69288fbee490", wantErr: `"4b825dc642cb6eb9a060e54bf8d69288fbee490" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseCommitID with 41 hex digits then returns an error", id: "4b825dc642cb6eb9a060e54bf8d69288fbee49040", wantErr: `"4b825dc642cb6eb9a060e54bf8d69288fbee49040" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseCommitID with 40 digits holding an uppercase one then returns an error", id: "4B825dc642cb6eb9a060e54bf8d69288fbee4904", wantErr: `"4B825dc642cb6eb9a060e54bf8d69288fbee4904" is not a hex object id of 40 or 64 digits`},
		{name: "when ParseCommitID with 40 characters holding a newline then returns an error", id: "4b825dc642cb6eb9a060e54bf8d69288fbee490\n", wantErr: `"4b825dc642cb6eb9a060e54bf8d69288fbee490\n" is not a hex object id of 40 or 64 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCommitID(tt.id)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
