package change

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type ScreenComment struct {
	Type     string         `json:"type"`
	FilePath string         `json:"filePath"`
	Position ScreenPosition `json:"position"`
	Body     string         `json:"body"`
	Author   string         `json:"author"`
}

type PacedComment struct {
	ScreenComment
	CreatedAt string `json:"createdAt"`
}

type ScreenPosition struct {
	Side  Side
	Start int
	End   int
}

func (p ScreenPosition) MarshalJSON() ([]byte, error) {
	line := any(struct {
		Start int `json:"start"`
		End   int `json:"end"`
	}{Start: p.Start, End: p.End})
	if p.Start == p.End {
		line = p.Start
	}
	position := func(side string) ([]byte, error) {
		return json.Marshal(struct {
			Side string `json:"side"`
			Line any    `json:"line"`
		}{Side: side, Line: line})
	}
	switch p.Side.(type) {
	case OldSide:
		return position("old")
	case NewSide:
		return position("new")
	}
	return nil, fmt.Errorf("the lines %d to %d are on no side: %v", p.Start, p.End, p.Side)
}

func PreloadComments(threads []ListedThread) ([]ScreenComment, error) {
	comments, unshown := []ScreenComment{}, error(nil)
	for _, thread := range threads {
		position := ScreenPosition{Side: thread.At.Side, Start: thread.At.Start, End: thread.At.End}
		kind := "thread"
		for _, entry := range thread.Entries {
			comment := ScreenComment{Type: kind, FilePath: thread.At.File, Position: position, Author: "human"}
			switch e := entry.(type) {
			case Answer:
				comment.Body = e.Answer
			case ThreadAnswer:
				comment.Body = e.Answer
			case Reply:
				stance, err := e.Stance.MarshalText()
				comment.Body, comment.Author, unshown = fmt.Sprintf("%s: %s", stance, e.Grounds), "agent", errors.Join(unshown, err)
			}
			comments, kind = append(comments, comment), "reply"
		}
	}
	return comments, unshown
}

func Paced(start time.Time, comments []ScreenComment) []PacedComment {
	paced := []PacedComment{}
	for at, comment := range comments {
		paced = append(paced, PacedComment{ScreenComment: comment, CreatedAt: start.UTC().Add(time.Duration(at) * time.Millisecond).Format("2006-01-02T15:04:05.000Z")})
	}
	return paced
}
