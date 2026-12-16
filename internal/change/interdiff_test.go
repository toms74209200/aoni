//go:build small

package change

import "testing"

func TestInterdiffSpan(t *testing.T) {
	tests := []struct {
		name      string
		interdiff Interdiff
		ends      Ends
		want      Span
	}{
		{name: "when Span with both trees kept then returns them", interdiff: Interdiff{From: Kept{Tree: "a"}, To: Kept{Tree: "b"}}, ends: Ends{Created: "c", Head: "h"}, want: Span{From: "a", To: "b"}},
		{name: "when Span with no tree kept before then returns the change from the tree of the creation", interdiff: Interdiff{From: Unkept{}, To: Kept{Tree: "b"}}, ends: Ends{Created: "c", Head: "h"}, want: Span{From: "c", To: "b"}},
		{name: "when Span with no tree kept by the review then returns the change to the tree of the branch head", interdiff: Interdiff{From: Kept{Tree: "a"}, To: Unkept{}}, ends: Ends{Created: "c", Head: "h"}, want: Span{From: "a", To: "h"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.interdiff.Span(tt.ends)

			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
