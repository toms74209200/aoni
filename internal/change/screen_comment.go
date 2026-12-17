package change

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	CreatedAt time.Time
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

//sumtype:decl
type Classifying interface {
	classifying()
}

type Unclassifying struct{}

type ClassifiedAs struct {
	Comment ScreenComment
}

func (Unclassifying) classifying() {}
func (ClassifiedAs) classifying()  {}

type spoken struct {
	Words       ScreenComment
	Classifying Classifying
}

func spokenOf(thread ListedThread) ([]spoken, error) {
	position := ScreenPosition{Side: thread.At.Side, Start: thread.At.Start, End: thread.At.End}
	said, unshown, kind := []spoken{}, error(nil), "thread"
	for _, entry := range thread.Entries {
		comment := ScreenComment{Type: kind, FilePath: thread.At.File, Position: position, Author: "human"}
		given := unclassified
		switch e := entry.(type) {
		case Answer:
			comment.Body = string(e.Answer)
		case ThreadAnswer:
			comment.Body, given = string(e.Answer), e.Classification
		case Reply:
			stance, err := e.Stance.MarshalText()
			comment.Body, comment.Author, unshown = fmt.Sprintf("%s: %s", stance, e.Grounds), "agent", errors.Join(unshown, err)
			given = e.Classification
		}
		read := []string{}
		switch severity := given.Severity.(type) {
		case ReadAsMust, ReadAsImo, ReadAsNit, ReadAsTask:
			name, err := severity.(encoding.TextMarshaler).MarshalText()
			read, unshown = append(read, fmt.Sprintf("read as %s", name)), errors.Join(unshown, err)
		case Unread:
		}
		switch given.ShiftRight.(type) {
		case ShiftedRight:
			read = append(read, "shift right")
		case NotShiftedRight:
			read = append(read, "not shift right")
		case Unmarked:
		}
		classifying := Classifying(Unclassifying{})
		if len(read) > 0 {
			classifying = ClassifiedAs{Comment: ScreenComment{Type: "reply", FilePath: thread.At.File, Position: position, Body: strings.Join(read, ", "), Author: "aoni"}}
		}
		said, kind = append(said, spoken{Words: comment, Classifying: classifying}), "reply"
	}
	return said, unshown
}

func PreloadComments(threads []ListedThread) ([]ScreenComment, error) {
	comments, unshown := []ScreenComment{}, error(nil)
	for _, thread := range threads {
		said, err := spokenOf(thread)
		unshown = errors.Join(unshown, err)
		for _, s := range said {
			comments = append(comments, s.Words)
			switch c := s.Classifying.(type) {
			case ClassifiedAs:
				comments = append(comments, c.Comment)
			case Unclassifying:
			}
		}
	}
	return comments, unshown
}

func Paced(start time.Time, comments []ScreenComment) []PacedComment {
	paced := []PacedComment{}
	for at, comment := range comments {
		paced = append(paced, PacedComment{ScreenComment: comment, CreatedAt: start.Add(time.Duration(at) * time.Millisecond)})
	}
	return paced
}
