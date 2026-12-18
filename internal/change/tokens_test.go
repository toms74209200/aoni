//go:build small

package change

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseSpent(t *testing.T) {
	tests := []struct {
		name    string
		records [][]byte
		want    *Tokens
		wantErr string
	}{
		{name: "when ParseSpent with no tokens recorded then returns none", records: nil, want: nil, wantErr: `<nil>`},
		{name: "when ParseSpent with the tokens of two stops then returns their sum by kind", records: [][]byte{[]byte(`{"input":1,"cache-creation":2,"cache-read":3,"output":4}`), []byte(`{"input":10,"cache-creation":20,"cache-read":30,"output":40}`)}, want: &Tokens{Input: 11, CacheCreation: 22, CacheRead: 33, Output: 44}, wantErr: `<nil>`},
		{name: "when ParseSpent with the tokens of a stop that read none then returns 0 of each kind", records: [][]byte{[]byte(`{"input":0,"cache-creation":0,"cache-read":0,"output":0}`)}, want: &Tokens{}, wantErr: `<nil>`},
		{name: "when ParseSpent with negative tokens then returns an error naming the record", records: [][]byte{[]byte(`{"input":-1}`)}, want: nil, wantErr: `the ledger is broken: the tokens of a stop {"input":-1}: the tally -1 is negative`},
		{name: "when ParseSpent with tokens that are not JSON then returns an error naming the record", records: [][]byte{[]byte(`{`)}, want: nil, wantErr: `the ledger is broken: the tokens of a stop {: unexpected end of JSON input`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSpent(tt.records)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("ParseSpent() = %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
