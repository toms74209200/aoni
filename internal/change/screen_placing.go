package change

import (
	"encoding/json"
	"fmt"
	"slices"
)

//sumtype:decl
type ScreenPlacing interface {
	screenPlacing()
}

type RepliesPlaced struct {
	Replies []ScreenReply
}

type ScreenRestart struct {
	Threads []ThreadID
}

func (RepliesPlaced) screenPlacing() {}
func (ScreenRestart) screenPlacing() {}

func ParsePlacing(listing []byte, copied ScreenCopy, open []ListedThread, replies []ScreenReply) (ScreenPlacing, error) {
	type place struct {
		File  string
		Side  string
		Start int
		End   int
	}
	var shown struct {
		Threads []struct {
			ID       ScreenID `json:"id"`
			FilePath string   `json:"filePath"`
			Position struct {
				Side string          `json:"side"`
				Line json.RawMessage `json:"line"`
			} `json:"position"`
		} `json:"threads"`
	}
	if err := json.Unmarshal(listing, &shown); err != nil {
		return nil, fmt.Errorf("the review screen gave no JSON of its threads: %w", err)
	}
	places := map[ScreenID]place{}
	for _, thread := range shown.Threads {
		var lines struct {
			Start int `json:"start"`
			End   int `json:"end"`
		}
		if err := json.Unmarshal(thread.Position.Line, &lines.Start); err == nil {
			lines.End = lines.Start
		} else if err := json.Unmarshal(thread.Position.Line, &lines); err != nil {
			return nil, fmt.Errorf("the review screen gives the thread %s on no lines: %s", thread.ID, thread.Position.Line)
		}
		places[thread.ID] = place{File: thread.FilePath, Side: thread.Position.Side, Start: lines.Start, End: lines.End}
	}
	screened := map[ThreadID]ScreenID{}
	for id, thread := range copied.Threads {
		screened[thread] = id
	}
	unplaced := []ThreadID{}
	for _, thread := range open {
		if _, on := screened[thread.ID]; !on {
			unplaced = append(unplaced, thread.ID)
		}
	}
	for _, reply := range replies {
		id := screened[reply.Shown.Thread]
		at, listed := places[id]
		for other, there := range places {
			if listed && other != id && there == at && !slices.Contains(unplaced, reply.Shown.Thread) {
				unplaced = append(unplaced, reply.Shown.Thread)
			}
		}
	}
	if len(unplaced) > 0 {
		return ScreenRestart{Threads: unplaced}, nil
	}
	return RepliesPlaced{Replies: replies}, nil
}
