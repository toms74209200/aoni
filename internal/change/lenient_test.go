//go:build small

package change

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestLenientUnmarshalJSON(t *testing.T) {
	type told struct {
		Count Lenient[*Tally]
		Name  Lenient[string]
		Kept  Tally
	}
	tests := []struct {
		name    string
		content string
		want    told
	}{
		{name: "when UnmarshalJSON with values of the types expected then returns them", content: `{"count":0,"name":"a","kept":1}`, want: told{Count: Lenient[*Tally]{Value: new(Tally(0))}, Name: Lenient[string]{Value: "a"}, Kept: 1}},
		{name: "when UnmarshalJSON with values of other types then returns none of them with the rest of the object", content: `{"count":"many","name":{"a":1},"kept":1}`, want: told{Kept: 1}},
		{name: "when UnmarshalJSON with a value its type refuses then returns none with the rest of the object", content: `{"count":-1,"kept":1}`, want: told{Kept: 1}},
		{name: "when UnmarshalJSON with null then returns none with the rest of the object", content: `{"count":null,"name":null,"kept":1}`, want: told{Kept: 1}},
		{name: "when UnmarshalJSON with a key written twice and another type last then returns none", content: `{"count":5,"count":"many","kept":1}`, want: told{Kept: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got told
			err := json.Unmarshal([]byte(tt.content), &got)

			if !reflect.DeepEqual(got, tt.want) || err != nil {
				t.Errorf("got %+v, %v, want %+v, <nil>", got, err, tt.want)
			}
		})
	}
}
