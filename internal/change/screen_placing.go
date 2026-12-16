package change

import "slices"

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

func ParsePlacing(listing ScreenListing, copied ScreenCopy, open []ListedThread, replies []ScreenReply) ScreenPlacing {
	places := map[ScreenID]ScreenPlace{}
	for _, thread := range listing.Threads {
		places[thread.ID] = thread.Place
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
		return ScreenRestart{Threads: unplaced}
	}
	return RepliesPlaced{Replies: replies}
}
