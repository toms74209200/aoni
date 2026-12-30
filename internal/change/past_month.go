package change

import (
	"maps"
	"slices"
	"strings"
	"time"
)

type RemoteRef struct {
	Object string
	Name   string
}

type PastMonth struct {
	Month    string
	Archives []RemoteRef
	Clones   []RemoteRef
}

func ParsePastMonths(listed string, at time.Time) []PastMonth {
	archives, clones := map[string][]RemoteRef{}, map[string][]RemoteRef{}
	for line := range strings.Lines(listed) {
		object, name, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		switch n := ParseTelemetryName(name).(type) {
		case ArchiveName:
			archives[n.Month] = append(archives[n.Month], RemoteRef{Object: object, Name: name})
		case CloneName:
			clones[n.Month] = append(clones[n.Month], RemoteRef{Object: object, Name: name})
		case NoMonth:
		}
	}
	months := map[string]PastMonth{}
	for month, refs := range clones {
		months[month] = PastMonth{Month: month, Archives: archives[month], Clones: refs}
	}
	for month, refs := range archives {
		if len(refs) > 1 {
			months[month] = PastMonth{Month: month, Archives: refs, Clones: clones[month]}
		}
	}
	running, past := at.UTC().Format("2006-01"), []PastMonth{}
	for _, month := range slices.Sorted(maps.Keys(months)) {
		if month < running {
			past = append(past, months[month])
		}
	}
	return past
}
