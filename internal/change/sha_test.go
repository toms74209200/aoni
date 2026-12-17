//go:build small

package change

import (
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseShaProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseSha with the hex digits of any object id then returns them", property: func(id [20]byte) bool {
			want := hex.EncodeToString(id[:])
			got, err := ParseSha(want)
			return err == nil && string(got) == want
		}},
		{name: "when ParseSha with the hex digits of any object id in capitals then returns them lowered", property: func(id [20]byte) bool {
			want := hex.EncodeToString(id[:])
			got, err := ParseSha(strings.ToUpper(want))
			return err == nil && string(got) == want
		}},
		{name: "when ParseSha with the hex digits of any SHA-256 object id then returns them", property: func(id [32]byte) bool {
			want := hex.EncodeToString(id[:])
			got, err := ParseSha(want)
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

func TestParseSha(t *testing.T) {
	tests := []struct {
		name    string
		sha     string
		want    Sha
		wantErr string
	}{
		{name: "when ParseSha with 7 hex digits then returns them", sha: "1234567", want: "1234567", wantErr: `<nil>`},
		{name: "when ParseSha with 7 hex digits in mixed case then returns them lowered", sha: "AbCdEf0", want: "abcdef0", wantErr: `<nil>`},
		{name: "when ParseSha with 6 hex digits then returns an error", sha: "123456", wantErr: `"123456" is not a sha of 7 or more hex digits`},
		{name: "when ParseSha with nothing then returns an error", sha: "", wantErr: `"" is not a sha of 7 or more hex digits`},
		{name: "when ParseSha with 7 characters holding one past f then returns an error", sha: "g1b2c3d", wantErr: `"g1b2c3d" is not a sha of 7 or more hex digits`},
		{name: "when ParseSha with 7 characters holding one past F then returns an error", sha: "G1B2C3D", wantErr: `"G1B2C3D" is not a sha of 7 or more hex digits`},
		{name: "when ParseSha with 7 hex digits and a newline then returns an error", sha: "1234567\n", wantErr: `"1234567\n" is not a sha of 7 or more hex digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSha(tt.sha)

			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
