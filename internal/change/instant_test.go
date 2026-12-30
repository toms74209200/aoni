//go:build small

package change

import (
	"fmt"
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

func TestParseInstant(t *testing.T) {
	tests := []struct {
		name    string
		at      time.Time
		want    Instant
		wantErr string
	}{
		{name: "when ParseInstant with the first time of the year 0 then returns it", at: time.UnixMilli(-62167219200000), want: -62167219200000, wantErr: "<nil>"},
		{name: "when ParseInstant with the last time of the year 9999 then returns it", at: time.UnixMilli(253402300799999), want: 253402300799999, wantErr: "<nil>"},
		{name: "when ParseInstant with a time that is in the year 9999 elsewhere alone then returns an error", at: time.UnixMilli(253402300800000).In(time.FixedZone("", -3600)), wantErr: "no time of the year 10000 is recorded: a record writes a year in four digits"},
		{name: "when ParseInstant with a time before the year 0 then returns an error", at: time.UnixMilli(-62167219200001), wantErr: "no time of the year -1 is recorded: a record writes a year in four digits"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := ParseInstant(tt.at); got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %d, %v, want %d, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestInstantUnmarshalText(t *testing.T) {
	tests := []struct {
		name    string
		written string
		want    Instant
		wantErr bool
	}{
		{name: "when UnmarshalText with a time of another zone then returns no error with the same time", written: "2026-12-29T03:02:03.456+02:00", want: 1798506123456},
		{name: "when UnmarshalText with a time that is in the year 10000 in UTC then returns an error", written: "9999-12-31T23:59:59-01:00", wantErr: true},
		{name: "when UnmarshalText with a word then returns an error", written: "yesterday", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Instant
			if err := got.UnmarshalText([]byte(tt.written)); got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got %d, %v, want %d, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
