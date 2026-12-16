package change

import (
	"encoding/json"
	"fmt"
)

type ScreenListing struct {
	Threads []ScreenThread
}

type ScreenThread struct {
	ID       ScreenID
	Place    ScreenPlace
	Messages []ScreenMessage
}

type ScreenPlace struct {
	File  string
	Side  string
	Start int
	End   int
}

type ScreenMessage struct {
	ID     ScreenID `json:"id"`
	Body   string   `json:"body"`
	Author string   `json:"author"`
}

func ParseScreenListing(listing []byte) (ScreenListing, error) {
	var shown struct {
		Threads []struct {
			ID       ScreenID `json:"id"`
			FilePath string   `json:"filePath"`
			Position struct {
				Side string          `json:"side"`
				Line json.RawMessage `json:"line"`
			} `json:"position"`
			Messages []ScreenMessage `json:"messages"`
		} `json:"threads"`
	}
	if err := json.Unmarshal(listing, &shown); err != nil {
		return ScreenListing{}, fmt.Errorf("the review screen gave no JSON of its threads: %w", err)
	}
	parsed := ScreenListing{Threads: []ScreenThread{}}
	for _, thread := range shown.Threads {
		var lines struct {
			Start int `json:"start"`
			End   int `json:"end"`
		}
		if err := json.Unmarshal(thread.Position.Line, &lines.Start); err == nil {
			lines.End = lines.Start
		} else if err := json.Unmarshal(thread.Position.Line, &lines); err != nil {
			return ScreenListing{}, fmt.Errorf("the review screen gives the thread %s on no lines: %s", thread.ID, thread.Position.Line)
		}
		parsed.Threads = append(parsed.Threads, ScreenThread{ID: thread.ID, Place: ScreenPlace{File: thread.FilePath, Side: thread.Position.Side, Start: lines.Start, End: lines.End}, Messages: thread.Messages})
	}
	return parsed, nil
}
