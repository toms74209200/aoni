//go:build small

package change

import (
	"reflect"
	"testing"
)

func TestPerChangedLine(t *testing.T) {
	tests := []struct {
		name   string
		tokens *Tokens
		lines  Tally
		want   Gauge
	}{
		{name: "when perChangedLine with no tokens then returns no value", tokens: nil, lines: 10, want: NoValue{}},
		{name: "when perChangedLine with no token spent then returns no value", tokens: &Tokens{}, lines: 10, want: NoValue{}},
		{name: "when perChangedLine with no line changed then returns no value", tokens: &Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, lines: 0, want: NoValue{}},
		{name: "when perChangedLine with tokens of every kind then returns their sum over the changed lines", tokens: &Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, lines: 4, want: Value(2.5)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := perChangedLine(tt.tokens, tt.lines)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
