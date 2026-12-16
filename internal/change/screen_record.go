package change

import (
	"encoding/json"
	"fmt"
)

type Port int

type ScreenID string

type ScreenIndex int

type SeenIndex int

//sumtype:decl
type RoundScreen interface {
	roundScreen()
}

type ScreenUnstarted struct {
	Index ScreenIndex
}

type ScreenStarted struct {
	Index ScreenIndex
}

//sumtype:decl
type ScreenRecord interface {
	screenRecord()
}

type Opened struct {
	Port Port   `json:"port"`
	URL  string `json:"url"`
}

type ThreadMapped struct {
	Thread ThreadID
	ID     ScreenID
}

type MessageSeen struct {
	Seen SeenIndex
	ID   ScreenID
}

type EntryShown struct {
	Thread ThreadID
	Entry  EntryIndex
}

func (ScreenUnstarted) roundScreen() {}
func (ScreenStarted) roundScreen()   {}

func (Opened) screenRecord()       {}
func (ThreadMapped) screenRecord() {}
func (MessageSeen) screenRecord()  {}
func (EntryShown) screenRecord()   {}

func ParseOpened(started []byte) (Opened, error) {
	var opened Opened
	if err := json.Unmarshal(started, &opened); err != nil {
		return Opened{}, fmt.Errorf("the review screen gave no JSON of its port and url: %w", err)
	}
	if opened.Port <= 0 || opened.URL == "" {
		return Opened{}, fmt.Errorf("the review screen gave no port and url in %s", started)
	}
	return opened, nil
}

func ParseRoundScreen(screens Count) (RoundScreen, error) {
	started, err := entries("review screens of the round", screens)
	if err != nil {
		return nil, err
	}
	if started == 0 {
		return ScreenUnstarted{Index: 0}, nil
	}
	return ScreenStarted{Index: ScreenIndex(started - 1)}, nil
}

func ParseScreenRecords(opened Opened, listing []byte, threads []ListedThread) ([]ScreenRecord, error) {
	var shown struct {
		Threads []struct {
			ID       ScreenID `json:"id"`
			Messages []struct {
				ID ScreenID `json:"id"`
			} `json:"messages"`
		} `json:"threads"`
	}
	if err := json.Unmarshal(listing, &shown); err != nil {
		return nil, fmt.Errorf("the review screen gave no JSON of its threads: %w", err)
	}
	if len(shown.Threads) != len(threads) {
		return nil, fmt.Errorf("the review screen shows %d threads, but aoni started it with the %d open threads of the round", len(shown.Threads), len(threads))
	}
	records, seen := []ScreenRecord{opened}, SeenIndex(0)
	for i, thread := range shown.Threads {
		if len(thread.Messages) != len(threads[i].Entries) {
			return nil, fmt.Errorf("the thread %s of the review screen holds %d messages, but aoni started it with the %d entries of the thread %d", thread.ID, len(thread.Messages), len(threads[i].Entries), threads[i].ID)
		}
		records = append(records, ThreadMapped{Thread: threads[i].ID, ID: thread.ID})
		for _, message := range thread.Messages {
			records, seen = append(records, MessageSeen{Seen: seen, ID: message.ID}), seen+1
		}
		for at := range EntryIndex(len(threads[i].Entries) - 1) {
			records = append(records, EntryShown{Thread: threads[i].ID, Entry: at})
		}
	}
	return records, nil
}
