//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseMergeable(t *testing.T) {
	tests := []struct {
		name      string
		mergeable string
		want      Mergeability
		wantErr   string
	}{
		{name: "when ParseMergeable with MERGEABLE then returns Mergeable", mergeable: "MERGEABLE", want: Mergeable{}, wantErr: `<nil>`},
		{name: "when ParseMergeable with CONFLICTING then returns Conflicting", mergeable: "CONFLICTING", want: Conflicting{}, wantErr: `<nil>`},
		{name: "when ParseMergeable with UNKNOWN then returns MergeUnknown", mergeable: "UNKNOWN", want: MergeUnknown{}, wantErr: `<nil>`},
		{name: "when ParseMergeable with a value in lowercase then returns an error", mergeable: "mergeable", want: nil, wantErr: `"mergeable" is not whether a pull request can be merged`},
		{name: "when ParseMergeable with no value then returns an error", mergeable: "", want: nil, wantErr: `"" is not whether a pull request can be merged`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMergeable(tt.mergeable)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("ParseMergeable(%q) = %#v, %v, want %#v, %s", tt.mergeable, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
