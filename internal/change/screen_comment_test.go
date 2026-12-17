//go:build small

package change

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPreloadComments(t *testing.T) {
	tests := []struct {
		name    string
		threads []ListedThread
		want    []ScreenComment
		wantErr string
	}{
		{name: "when PreloadComments with no thread then returns no comment", threads: []ListedThread{}, want: []ScreenComment{}, wantErr: `<nil>`},
		{name: "when PreloadComments with a comment alone then returns a thread of the human", threads: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}}}}, want: []ScreenComment{{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "a", Author: "human"}}, wantErr: `<nil>`},
		{name: "when PreloadComments with a reply and an answer then returns them as replies of the agent and of the human at the place of the thread", threads: []ListedThread{{ID: 1, At: Position{File: "f", Side: OldSide{}, Start: 2, End: 3}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: PushBack{}, Grounds: "g"}, ThreadAnswer{Answer: "b"}}}}, want: []ScreenComment{
			{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: OldSide{}, Start: 2, End: 3}, Body: "a", Author: "human"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: OldSide{}, Start: 2, End: 3}, Body: "push-back: g", Author: "agent"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: OldSide{}, Start: 2, End: 3}, Body: "b", Author: "human"},
		}, wantErr: `<nil>`},
		{name: "when PreloadComments with a reply that classifies the thread then returns the message of aoni of its classification right after it", threads: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, Reply{Stance: Agree{}, Grounds: "g", Classification: Classification{Severity: ReadAsMust{Policy: NoPolicy{}}, ShiftRight: ShiftedRight{}}}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: Unread{}, ShiftRight: Unmarked{}}}}}}, want: []ScreenComment{
			{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "a", Author: "human"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "agree: g", Author: "agent"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "read as must, shift right", Author: "aoni"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "b", Author: "human"},
		}, wantErr: `<nil>`},
		{name: "when PreloadComments with an answer that reads the thread alone then returns the message of aoni of its severity alone", threads: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: ReadAsNit{}, ShiftRight: Unmarked{}}}}}}, want: []ScreenComment{
			{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "a", Author: "human"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "b", Author: "human"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "read as nit", Author: "aoni"},
		}, wantErr: `<nil>`},
		{name: "when PreloadComments with an answer that marks the thread not shift right alone then returns the message of aoni of its mark alone", threads: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}, ThreadAnswer{Answer: "b", Classification: Classification{Severity: Unread{}, ShiftRight: NotShiftedRight{}}}}}}, want: []ScreenComment{
			{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "a", Author: "human"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "b", Author: "human"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "not shift right", Author: "aoni"},
		}, wantErr: `<nil>`},
		{name: "when PreloadComments with two threads then returns each opened in order", threads: []ListedThread{{ID: 1, At: Position{File: "f", Side: NewSide{}, Start: 1, End: 1}, Entries: Talk{Answer{Answer: "a"}}}, {ID: 3, At: Position{File: "g", Side: NewSide{}, Start: 4, End: 4}, Entries: Talk{Answer{Answer: "c"}}}}, want: []ScreenComment{
			{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "a", Author: "human"},
			{Type: "thread", FilePath: "g", Position: ScreenPosition{Side: NewSide{}, Start: 4, End: 4}, Body: "c", Author: "human"},
		}, wantErr: `<nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PreloadComments(tt.threads)

			if !reflect.DeepEqual(got, tt.want) || !strings.HasPrefix(fmt.Sprint(err), tt.wantErr) {
				t.Errorf("got %#v, %v, want %#v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestPaced(t *testing.T) {
	tests := []struct {
		name     string
		start    time.Time
		comments []ScreenComment
		want     []PacedComment
	}{
		{name: "when Paced with no comment then returns no comment", start: time.Unix(1700000000, 0), comments: []ScreenComment{}, want: []PacedComment{}},
		{name: "when Paced with comments then returns each created a millisecond after the one before it from the start", start: time.Date(2026, 12, 16, 9, 0, 0, 999000000, time.UTC), comments: []ScreenComment{
			{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "a", Author: "human"},
			{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "push-back: g", Author: "agent"},
			{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "c", Author: "human"},
		}, want: []PacedComment{
			{ScreenComment: ScreenComment{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "a", Author: "human"}, CreatedAt: time.Date(2026, 12, 16, 9, 0, 0, 999000000, time.UTC)},
			{ScreenComment: ScreenComment{Type: "reply", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "push-back: g", Author: "agent"}, CreatedAt: time.Date(2026, 12, 16, 9, 0, 1, 0, time.UTC)},
			{ScreenComment: ScreenComment{Type: "thread", FilePath: "f", Position: ScreenPosition{Side: NewSide{}, Start: 1, End: 1}, Body: "c", Author: "human"}, CreatedAt: time.Date(2026, 12, 16, 9, 0, 1, 1000000, time.UTC)},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Paced(tt.start, tt.comments)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestScreenPositionMarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		position ScreenPosition
		want     string
		wantErr  string
	}{
		{name: "when MarshalJSON with a single line on the new side then returns the line as a number", position: ScreenPosition{Side: NewSide{}, Start: 3, End: 3}, want: `{"side":"new","line":3}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with a range on the old side then returns its start and end", position: ScreenPosition{Side: OldSide{}, Start: 1, End: 2}, want: `{"side":"old","line":{"start":1,"end":2}}`, wantErr: `<nil>`},
		{name: "when MarshalJSON with no side then returns an error", position: ScreenPosition{Start: 1, End: 2}, want: ``, wantErr: `the lines 1 to 2 are on no side: <nil>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.position.MarshalJSON()

			if string(got) != tt.want || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("got %s, %v, want %s, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
