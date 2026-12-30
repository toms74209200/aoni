//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestParseExchange(t *testing.T) {
	type asked struct {
		remote string
		since  Instant
	}
	tests := []struct {
		name      string
		remotes   []RemoteSharing
		failures  map[string]error
		want      string
		wantAsked []asked
	}{
		{name: "when ParseExchange with no remote then returns that nobody shares", want: "change.NobodyShares {}"},
		{name: "when ParseExchange with remotes that share nothing then returns that nobody shares", remotes: []RemoteSharing{{Remote: "origin", Sharing: Unshared{}}, {Remote: "fork", Sharing: Unshared{}}}, want: "change.NobodyShares {}"},
		{name: "when ParseExchange with some remotes that share then returns that it was exchanged with each of them from its own day on", remotes: []RemoteSharing{{Remote: "origin", Sharing: SharedSince(1)}, {Remote: "fork", Sharing: Unshared{}}, {Remote: "upstream", Sharing: SharedSince(2)}}, want: "change.Exchanged {[origin upstream]}", wantAsked: []asked{{remote: "origin", since: 1}, {remote: "upstream", since: 2}}},
		{name: "when ParseExchange with remotes that fail then returns the failure of each after the others got theirs", remotes: []RemoteSharing{{Remote: "origin", Sharing: SharingUnread{Err: errors.New("no day")}}, {Remote: "fork", Sharing: SharedSince(1)}, {Remote: "upstream", Sharing: SharedSince(2)}}, failures: map[string]error{"fork": errors.New("no route")}, want: "the remote \"origin\": no day\nthe remote \"fork\": no route", wantAsked: []asked{{remote: "fork", since: 1}, {remote: "upstream", since: 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var told []asked
			exchange := ParseExchange(tt.remotes, func(remote string, since Instant) error {
				told = append(told, asked{remote: remote, since: since})
				return tt.failures[remote]
			})
			var got string
			switch e := exchange.(type) {
			case ExchangeFailed:
				got = e.Err.Error()
			case NobodyShares, Exchanged:
				got = fmt.Sprint(reflect.TypeOf(e), e)
			}
			if got != tt.want || !slices.Equal(told, tt.wantAsked) {
				t.Errorf("got %s asking %v, want %s asking %v", got, told, tt.want, tt.wantAsked)
			}
		})
	}
}
