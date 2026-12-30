//go:build small

package change

import (
	"fmt"
	"testing"
)

func TestParsePlaces(t *testing.T) {
	tests := []struct {
		name    string
		printed string
		want    Places
		wantErr string
	}{
		{name: "when ParsePlaces with a line each then returns both", printed: "/repo/.git\n/repo/linked\n", want: Places{CommonDir: "/repo/.git", TopLevel: "/repo/linked"}, wantErr: "<nil>"},
		{name: "when ParsePlaces with a line alone then returns an error", printed: "/repo\n", want: Places{}, wantErr: "git did not tell the git directory and the root of the working tree on a line each: \"/repo\\n\""},
		{name: "when ParsePlaces with a root that has a line break in its name then returns an error", printed: "/re\npo/.git\n/re\npo\n", want: Places{}, wantErr: "git did not tell the git directory and the root of the working tree on a line each: \"/re\\npo/.git\\n/re\\npo\\n\""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePlaces(tt.printed)
			if got != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
