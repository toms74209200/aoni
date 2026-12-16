package change

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type ScreenListing struct {
	Threads []ScreenThread
}

type ScreenThread struct {
	ID       ScreenID
	Place    ScreenPlace
	Messages []ScreenMessage
}

//sumtype:decl
type ScreenPlace interface {
	screenPlace()
}

type KnownPlace struct {
	At Position
}

type UnknownPlace struct {
	Reason string
}

func (KnownPlace) screenPlace()   {}
func (UnknownPlace) screenPlace() {}

type ScreenMessage struct {
	ID     ScreenID `json:"id"`
	Body   string   `json:"body"`
	Author string   `json:"author"`
}

func ParseScreenListing(listing []byte) (ScreenListing, error) {
	var shown struct {
		Threads []struct {
			ID       ScreenID        `json:"id"`
			FilePath json.RawMessage `json:"filePath"`
			Position struct {
				Side json.RawMessage `json:"side"`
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
		fields := map[string]json.RawMessage{"start": json.RawMessage(strconv.Itoa(lines.Start)), "end": json.RawMessage(strconv.Itoa(lines.End))}
		for key, value := range map[string]json.RawMessage{"file": thread.FilePath, "side": thread.Position.Side} {
			if value != nil {
				fields[key] = value
			}
		}
		at, err := positionOf("at", fields)
		place := ScreenPlace(KnownPlace{At: at})
		if err != nil {
			place = UnknownPlace{Reason: err.Error()}
		}
		parsed.Threads = append(parsed.Threads, ScreenThread{ID: thread.ID, Place: place, Messages: thread.Messages})
	}
	return parsed, nil
}
