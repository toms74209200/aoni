//go:build small

package change

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"testing/quick"
	"time"
)

func TestParseSharing(t *testing.T) {
	tests := []struct {
		name string
		file string
		want Sharing
	}{
		{name: "when ParseSharing with an empty file then returns that nothing is shared", file: ``, want: Unshared{}},
		{name: "when ParseSharing with other settings alone then returns that nothing is shared", file: "[limits]\nfailures = 3\n", want: Unshared{}},
		{name: "when ParseSharing with other settings of the telemetry then returns that nothing is shared", file: "[telemetry]\nshare = true\n", want: Unshared{}},
		{name: "when ParseSharing with a day then returns the start of the day in UTC", file: "[telemetry]\nshare-since = 2026-12-29\n", want: SharedSince(1798502400000)},
		{name: "when ParseSharing with a day before 1970 then returns the start of the day in UTC", file: "[telemetry]\nshare-since = 1969-12-31\n", want: SharedSince(-86400000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseSharing([]byte(tt.file)); got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseSharingWithNoDay(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr string
	}{
		{name: "when ParseSharing with a truth value then returns that no day can be read", file: "[telemetry]\nshare-since = true\n", wantErr: "share-since is a day such as 2026-12-29 without quotes, not true"},
		{name: "when ParseSharing with a day in quotes then returns that no day can be read", file: "[telemetry]\nshare-since = \"2026-12-01\"\n", wantErr: "share-since is a day such as 2026-12-29 without quotes, not 2026-12-01"},
		{name: "when ParseSharing with a time then returns that no day can be read", file: "[telemetry]\nshare-since = 2026-12-01T00:00:00Z\n", wantErr: "share-since is a day such as 2026-12-29 without quotes, not 2026-12-01 00:00:00 +0000 UTC"},
		{name: "when ParseSharing with a time of no zone then returns that no day can be read", file: "[telemetry]\nshare-since = 2026-12-01T00:00:00\n", wantErr: "share-since is a day such as 2026-12-29 without quotes, not 2026-12-01 00:00:00 +0000 datetime-local"},
		{name: "when ParseSharing with a telemetry that is no table then returns that no day can be read", file: "telemetry = 1\n", wantErr: "cannot read share-since: toml: line 1 (last key \"telemetry\"): type mismatch"},
		{name: "when ParseSharing with a file that is no TOML then returns that no day can be read", file: "[telemetry\n", wantErr: "cannot read share-since: toml: line 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, unread := ParseSharing([]byte(tt.file)).(SharingUnread)
			if !unread || !strings.HasPrefix(got.Err.Error(), tt.wantErr) {
				t.Errorf("got %v, want the error %s", got, tt.wantErr)
			}
		})
	}
}

func TestParseSharingLaws(t *testing.T) {
	tests := []struct {
		name   string
		file   string
		layout string
		start  time.Time
		years  int
		months int
		days   int
	}{
		{name: "when ParseSharing with any day then returns its first instant", file: "[telemetry]\nshare-since = %s\n", layout: time.DateOnly, start: time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC), years: 9999, months: 12, days: 31},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := func(year, month, day uint16) bool {
				since := tt.start.AddDate(int(year)%tt.years, int(month)%tt.months, int(day)%tt.days)
				return ParseSharing(fmt.Appendf(nil, tt.file, since.Format(tt.layout))) == Sharing(SharedSince(since.UnixMilli()))
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseRemoteSharings(t *testing.T) {
	tests := []struct {
		name    string
		heads   RemoteHeads
		files   []Object
		failing error
		want    []RemoteSharing
		wantErr string
	}{
		{name: "when ParseRemoteSharings with no remote then returns none", heads: RemoteHeads{}, want: []RemoteSharing{}, wantErr: "<nil>"},
		{name: "when ParseRemoteSharings with a file then no file then a directory then returns what each remote shares", heads: RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "fork", Branch: "main"}, {Remote: "upstream", Branch: "main"}}, files: []Object{Blob{Content: strings.NewReader("[telemetry]\nshare-since = 1970-01-02\n")}, NoObject{}, OtherObject{}}, want: []RemoteSharing{
			{Remote: "origin", Sharing: SharedSince(86400000)}, {Remote: "fork", Sharing: Unshared{}}, {Remote: "upstream", Sharing: SharingUnread{Err: errors.New("cannot read share-since: .shampoo/settings.toml is no file")}},
		}, wantErr: "<nil>"},
		{name: "when ParseRemoteSharings with fewer files than remotes then returns an error", heads: RemoteHeads{{Remote: "origin", Branch: "trunk"}}, wantErr: "git told fewer settings files than there are remotes"},
		{name: "when ParseRemoteSharings with more files than remotes then returns an error", heads: RemoteHeads{}, files: []Object{NoObject{}}, wantErr: "git told more settings files than there are remotes"},
		{name: "when ParseRemoteSharings with a git that failed then returns the failure", heads: RemoteHeads{{Remote: "origin", Branch: "trunk"}}, failing: errors.New("exit status 128"), wantErr: "exit status 128"},
		{name: "when ParseRemoteSharings with a file that cannot be read on then returns the error", heads: RemoteHeads{{Remote: "origin", Branch: "trunk"}}, files: []Object{Blob{Content: iotest.ErrReader(io.ErrUnexpectedEOF)}}, wantErr: "unexpected EOF"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRemoteSharings(tt.heads, func(yield func(Object, error) bool) {
				for _, file := range tt.files {
					if !yield(file, nil) {
						return
					}
				}
				if tt.failing != nil {
					yield(nil, tt.failing)
				}
			})
			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %+v, %v, want %+v, %s", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestRemoteHeadsSettingsFiles(t *testing.T) {
	tests := []struct {
		name  string
		heads RemoteHeads
		want  string
	}{
		{name: "when SettingsFiles with no remote then returns none", heads: RemoteHeads{}, want: ""},
		{name: "when SettingsFiles with two remotes then returns the file on the default branch of each as fetched", heads: RemoteHeads{{Remote: "origin", Branch: "trunk"}, {Remote: "up/stream", Branch: "rel/1"}}, want: "refs/remotes/origin/trunk:.shampoo/settings.toml\nrefs/remotes/up/stream/rel/1:.shampoo/settings.toml\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.heads.SettingsFiles(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
