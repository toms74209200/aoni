package change

import (
	"encoding/json"
	"fmt"
)

type Port int

type Pid int

type ScreenID string

type ScreenIndex int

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
	Pid  Pid    `json:"pid"`
}

type ScreenStart struct {
	Opened
	Threads []Preloaded `json:"threads"`
}

type Preloaded struct {
	Thread   ThreadID   `json:"thread"`
	ID       ScreenID   `json:"id"`
	Messages []ScreenID `json:"messages"`
}

type EntryShown struct {
	Thread ThreadID
	Entry  EntryIndex
}

func (ScreenUnstarted) roundScreen() {}
func (ScreenStarted) roundScreen()   {}

func (ScreenStart) screenRecord() {}
func (EntryShown) screenRecord()  {}

func ParseOpened(started []byte) (Opened, error) {
	var opened Opened
	if err := json.Unmarshal(started, &opened); err != nil {
		return Opened{}, fmt.Errorf("the review screen gave no JSON of its port, url and pid: %w", err)
	}
	if opened.Port <= 0 || opened.URL == "" || opened.Pid <= 0 {
		return Opened{}, fmt.Errorf("the review screen gave no port, url and pid in %s", started)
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

func ParseScreenStart(opened Opened, listing []byte, threads []ListedThread) (ScreenStart, error) {
	var shown struct {
		Threads []struct {
			ID       ScreenID `json:"id"`
			Messages []struct {
				ID ScreenID `json:"id"`
			} `json:"messages"`
		} `json:"threads"`
	}
	if err := json.Unmarshal(listing, &shown); err != nil {
		return ScreenStart{}, fmt.Errorf("the review screen gave no JSON of its threads: %w", err)
	}
	if len(shown.Threads) != len(threads) {
		return ScreenStart{}, fmt.Errorf("the review screen shows %d threads, but aoni started it with the %d open threads of the round", len(shown.Threads), len(threads))
	}
	start := ScreenStart{Opened: opened, Threads: []Preloaded{}}
	for i, thread := range shown.Threads {
		if len(thread.Messages) != len(threads[i].Entries) {
			return ScreenStart{}, fmt.Errorf("the thread %s of the review screen holds %d messages, but aoni started it with the %d entries of the thread %d", thread.ID, len(thread.Messages), len(threads[i].Entries), threads[i].ID)
		}
		preloaded := Preloaded{Thread: threads[i].ID, ID: thread.ID, Messages: []ScreenID{}}
		for _, message := range thread.Messages {
			preloaded.Messages = append(preloaded.Messages, message.ID)
		}
		start.Threads = append(start.Threads, preloaded)
	}
	return start, nil
}
