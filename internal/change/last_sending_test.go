//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestParseLastSending(t *testing.T) {
	tests := []struct {
		name   string
		remote string
		listed string
		want   LastSending
	}{
		{name: "when ParseLastSending with no ref then returns that nothing was sent", remote: "origin", listed: "", want: NothingSent{}},
		{name: "when ParseLastSending with the refs of a remote whose name goes on after a slash alone then returns that nothing was sent", remote: "up", listed: "refs/aoni/sent/up/stream/2026-12/W\n4b825dc642cb6eb9a060e54bf8d69288fbee4904\nAdd 29/0001.jsonl\n\n[]\n\x00\n", want: NothingSent{}},
		{name: "when ParseLastSending with the ref of a sending then returns where it went with what the remote holds", remote: "up/stream", listed: "refs/aoni/sent/up/stream/2026-12/W\n4b825dc642cb6eb9a060e54bf8d69288fbee4904\nAdd 09/0010.jsonl\n\n[{\"since\":\"1970-01-02T00:00:00.000Z\",\"through\":\"B\"},{\"since\":\"1970-01-01T00:00:00.000Z\",\"through\":\"A\"}]\n\x00\n", want: SentLast{Month: "2026-12", Writer: "W", Commit: "4b825dc642cb6eb9a060e54bf8d69288fbee4904", Day: 9, Number: 10, Holds: []Delivery{{Since: 86400000, Through: "B"}, {Since: 0, Through: "A"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLastSending(tt.remote, tt.listed)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, %v, want %+v", got, err, tt.want)
			}
		})
	}
}

func TestParseLastSendingOfNobody(t *testing.T) {
	tests := []struct {
		name   string
		remote string
		listed string
	}{
		{name: "when ParseLastSending with a ref at no object id then returns an error", remote: "origin", listed: "refs/aoni/sent/origin/2026-12/W\nx\nAdd 09/0010.jsonl\n\n[]\n\x00\n"},
		{name: "when ParseLastSending with a commit that names no file then returns an error", remote: "origin", listed: "refs/aoni/sent/origin/2026-12/W\n4b825dc642cb6eb9a060e54bf8d69288fbee4904\nFix it\n\n[]\n\x00\n"},
		{name: "when ParseLastSending with a commit that does not tell what the remote holds then returns an error", remote: "origin", listed: "refs/aoni/sent/origin/2026-12/W\n4b825dc642cb6eb9a060e54bf8d69288fbee4904\nAdd 09/0010.jsonl\n\x00\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := ParseLastSending(tt.remote, tt.listed); err == nil || got != nil {
				t.Errorf("got %+v, %v, want an error alone", got, err)
			}
		})
	}
}
