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

func TestWordOfProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when wordOf with words holding more than white space then returns them as they are", property: func(before, after string) bool {
			said := before + "w" + after
			value, err := json.Marshal(said)
			if err != nil {
				return false
			}
			var got Word
			err = wordOf(&got)("p", value)
			return err == nil && got == Word(said)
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

func TestWordOf(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		value   string
		want    Word
		wantErr string
	}{
		{name: "when wordOf with an empty string then returns an error naming the path", path: "p", value: `""`, wantErr: `p is empty, null or only white space`},
		{name: "when wordOf with null then returns an error naming the path", path: "p", value: `null`, wantErr: `p is empty, null or only white space`},
		{name: "when wordOf with a space then returns an error naming the path", path: "p", value: `" "`, wantErr: `p is empty, null or only white space`},
		{name: "when wordOf with a tab and a line feed then returns an error naming the path", path: "p", value: `"\t\n"`, wantErr: `p is empty, null or only white space`},
		{name: "when wordOf with a no-break space then returns an error naming the path", path: "p", value: `"\u00a0"`, wantErr: `p is empty, null or only white space`},
		{name: "when wordOf with an em space then returns an error naming the path", path: "p", value: `"\u2003"`, wantErr: `p is empty, null or only white space`},
		{name: "when wordOf with an ideographic space then returns an error naming the path", path: "p", value: `"\u3000"`, wantErr: `p is empty, null or only white space`},
		{name: "when wordOf with white space of every kind then returns an error naming the path", path: "p", value: `" \t\n\u00a0\u2003\u3000"`, wantErr: `p is empty, null or only white space`},
		{name: "when wordOf with a word between white space then returns it with its white space", path: "p", value: `"\u3000understood "`, want: Word("\u3000understood "), wantErr: `<nil>`},
		{name: "when wordOf with a number then returns an error naming the path", path: "p", value: `1`, wantErr: `p is of the wrong type: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Word
			err := wordOf(&got)(tt.path, json.RawMessage(tt.value))

			if got != tt.want || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestWordsOf(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		value   string
		want    []Word
		wantErr string
	}{
		{name: "when wordsOf with words then returns them", path: "p", value: `["a", " b"]`, want: []Word{"a", " b"}, wantErr: `<nil>`},
		{name: "when wordsOf with no item then returns an error naming the path", path: "p", value: `[]`, wantErr: `p holds no item`},
		{name: "when wordsOf with an item of only white space then returns an error naming the item", path: "p", value: `["a", " \t\n\u00a0\u2003\u3000"]`, wantErr: `p[1] is empty, null or only white space`},
		{name: "when wordsOf with a null item then returns an error naming the item", path: "p", value: `[null]`, wantErr: `p[0] is empty, null or only white space`},
		{name: "when wordsOf with null then returns an error naming the path", path: "p", value: `null`, wantErr: `p is not a JSON list: null`},
		{name: "when wordsOf with a string then returns an error naming the path", path: "p", value: `"a"`, wantErr: `p is not a JSON list: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []Word
			err := wordsOf(&got)(tt.path, json.RawMessage(tt.value))

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
