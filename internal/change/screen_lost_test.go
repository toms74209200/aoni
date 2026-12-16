//go:build small

package change

import (
	"errors"
	"fmt"
	"testing"
)

func TestNotInNewScreen(t *testing.T) {
	tests := []struct {
		name    string
		refused []error
		url     string
		want    string
	}{
		{name: "when NotInNewScreen with no refusal then returns none", refused: []error{}, url: "http://localhost:4967", want: `[]`},
		{name: "when NotInNewScreen with two refusals then returns each naming the url of the new screen", refused: []error{errors.New(`the message m3 "Keep the login name after all" of the review screen is not recorded: the thread 1 is resolved`), errors.New(`the message m4 "" of the review screen is not recorded: answer is empty or null`)}, url: "http://localhost:4967", want: `[the message m3 "Keep the login name after all" of the review screen is not recorded: the thread 1 is resolved; it is not in the new review screen at http://localhost:4967, so the human writes it again there if it is still meant the message m4 "" of the review screen is not recorded: answer is empty or null; it is not in the new review screen at http://localhost:4967, so the human writes it again there if it is still meant]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NotInNewScreen(tt.refused, tt.url)

			if fmt.Sprint(got) != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
