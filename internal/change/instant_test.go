//go:build small

package change

import (
	"testing"
	"testing/quick"
	"time"
)

func TestInstantMarshalText(t *testing.T) {
	tests := []struct {
		name   string
		layout string
		width  int
		years  time.Duration
	}{
		{name: "when MarshalText with any time then returns it in UTC to the millisecond in a text of one width", layout: time.RFC3339, width: 24, years: 200 * 365 * 24 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(ms int64) bool {
				instant := Instant(ms % tt.years.Milliseconds())
				got, err := instant.MarshalText()
				read, parseErr := time.Parse(tt.layout, string(got))
				return err == nil && parseErr == nil && len(got) == tt.width && read.UnixMilli() == int64(instant) && read.Location() == time.UTC
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
