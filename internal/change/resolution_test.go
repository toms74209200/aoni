//go:build small

package change

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func TestParseResolutionProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when ParseResolution with a positive id accepted then returns the id accepted", property: func(id uint16) bool {
			input, err := json.Marshal(map[string]any{"id": int(id) + 1, "resolution": "accepted"})
			if err != nil {
				return false
			}
			got, err := ParseResolution(input)
			return err == nil && reflect.DeepEqual(got, Resolution{ID: FindingID(id) + 1, Settlement: Accepted{}})
		}},
		{name: "when ParseResolution with a positive id declined then returns the id declined", property: func(id uint16) bool {
			input, err := json.Marshal(map[string]any{"id": int(id) + 1, "resolution": "declined"})
			if err != nil {
				return false
			}
			got, err := ParseResolution(input)
			return err == nil && reflect.DeepEqual(got, Resolution{ID: FindingID(id) + 1, Settlement: Declined{}})
		}},
		{name: "when ParseResolution with an id below 1 then returns an error naming the id", property: func(below uint16) bool {
			input, err := json.Marshal(map[string]any{"id": -int(below), "resolution": "accepted"})
			if err != nil {
				return false
			}
			_, err = ParseResolution(input)
			return fmt.Sprint(err) == fmt.Sprintf("the id %d names no finding: ids count the findings of the review from 1", -int(below))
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

func TestParseResolution(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Resolution
		wantErr string
	}{
		{name: "when ParseResolution with the first finding accepted then returns it", input: `{"id": 1, "resolution": "accepted"}`, want: Resolution{ID: 1, Settlement: Accepted{}}, wantErr: `<nil>`},
		{name: "when ParseResolution with the id 0 then returns an error", input: `{"id": 0, "resolution": "accepted"}`, wantErr: `the id 0 names no finding: ids count the findings of the review from 1`},
		{name: "when ParseResolution with an unknown resolution then returns an error naming it", input: `{"id": 1, "resolution": "rejected"}`, wantErr: `the resolution "rejected" is neither accepted nor declined`},
		{name: "when ParseResolution with no resolution then returns an error", input: `{"id": 1}`, wantErr: `the resolution "" is neither accepted nor declined`},
		{name: "when ParseResolution with input that is not JSON then returns an error", input: `1 accepted`, wantErr: `the resolution is not one JSON object of an id and a resolution: `},
		{name: "when ParseResolution with an id that is not a number then returns an error", input: `{"id": "1", "resolution": "accepted"}`, wantErr: `the resolution is not one JSON object of an id and a resolution: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseResolution([]byte(tt.input))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestMarshalTextOfSettlement(t *testing.T) {
	tests := []struct {
		name       string
		settlement Settlement
		want       string
	}{
		{name: "when MarshalText with Accepted then returns accepted", settlement: Accepted{}, want: "accepted"},
		{name: "when MarshalText with Declined then returns declined", settlement: Declined{}, want: "declined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.settlement.MarshalText()

			if string(got) != tt.want || err != nil {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
