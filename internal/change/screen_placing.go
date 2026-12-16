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
	places := map[ScreenID]Position{}
	for _, thread := range listing.Threads {
		if copied.Notes[thread.ID] {
			switch thread.Touch.(type) {
			case Untouched:
				continue
			case Touched:
			}
		}
		switch place := thread.Place.(type) {
		case KnownPlace:
			places[thread.ID] = place.At
		case UnknownPlace:
		}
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
		id := screened[reply.Mark.MarkedThread()]
		at, listed := places[id]
		if !listed || slices.Contains(unplaced, reply.Mark.MarkedThread()) {
			continue
		}
		for other, there := range places {
			if other != id && there == at {
				unplaced = append(unplaced, reply.Mark.MarkedThread())
				break
			}
		}
	}
	if len(unplaced) > 0 {
		return ScreenRestart{Threads: unplaced}
	}
	return RepliesPlaced{Replies: replies}
}
