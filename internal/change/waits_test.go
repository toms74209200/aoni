//go:build small

package change

import (
	"encoding/json"
	"fmt"
	"testing"
	"testing/quick"
	"time"
)

func TestWaitedProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when MarshalJSON with a wait then returns its whole minutes that UnmarshalJSON reads back", property: func(minutes uint16, seconds uint8) bool {
			content, err := json.Marshal(Waited(time.Duration(minutes)*time.Minute + time.Duration(seconds%60)*time.Second))
			var got Waited
			unmarshalErr := json.Unmarshal(content, &got)
			return err == nil && unmarshalErr == nil && string(content) == fmt.Sprint(minutes) && got == Waited(time.Duration(minutes)*time.Minute)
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

func TestWaitedUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{name: "when UnmarshalJSON with a negative number of minutes then returns an error", content: `-1`, wantErr: `the wait of -1 minutes is negative`},
		{name: "when UnmarshalJSON with a fraction of a minute then returns an error", content: `1.5`, wantErr: `the wait is not a whole number of minutes: json: cannot unmarshal number 1.5 into Go value of type int64`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Waited

			err := json.Unmarshal([]byte(tt.content), &got)

			if fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %v, want %s", err, tt.wantErr)
			}
		})
	}
}
