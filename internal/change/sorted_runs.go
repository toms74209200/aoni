package change

import (
	"bufio"
	"cmp"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"iter"
	"slices"
)

type nextPlaced func() (PlacedRecord, error)

type sortedRun struct {
	first PlacedRecord
	rest  nextPlaced
}

type sortedRuns struct {
	order func(PlacedRecord, PlacedRecord) int
	runs  []sortedRun
}

func parseSortedRuns(placed iter.Seq2[PlacedRecord, error], order func(PlacedRecord, PlacedRecord) int, held int, open func() (io.ReadWriteCloser, error)) (sortedRuns, error) {
	sorted, latest, size := sortedRuns{order: order}, []PlacedRecord{}, 0
	for record, err := range placed {
		if err != nil {
			return sortedRuns{}, err
		}
		latest, size = append(latest, record), size+len(record.Record)
		if size < held {
			continue
		}
		slices.SortFunc(latest, order)
		rest, err := keep(latest, open)
		if err != nil {
			return sortedRuns{}, fmt.Errorf("cannot put the telemetry in order: %w", err)
		}
		if err := sorted.enter(rest); err != nil {
			return sortedRuns{}, err
		}
		latest, size = latest[:0], 0
	}
	slices.SortFunc(latest, order)
	return sorted, sorted.enter(func() (PlacedRecord, error) {
		if len(latest) == 0 {
			return PlacedRecord{}, io.EOF
		}
		first := latest[0]
		latest = latest[1:]
		return first, nil
	})
}

func keep(run []PlacedRecord, open func() (io.ReadWriteCloser, error)) (nextPlaced, error) {
	file, err := open()
	if err != nil {
		return nil, err
	}
	buffer := bufio.NewWriter(file)
	writing := gob.NewEncoder(buffer)
	for _, record := range run {
		err = cmp.Or(err, writing.Encode(record))
	}
	if err := cmp.Or(err, buffer.Flush()); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	reading := gob.NewDecoder(bufio.NewReader(file))
	return func() (PlacedRecord, error) {
		var record PlacedRecord
		err := reading.Decode(&record)
		if errors.Is(err, io.EOF) {
			return PlacedRecord{}, cmp.Or(file.Close(), err)
		}
		return record, err
	}, nil
}

func (s *sortedRuns) enter(rest nextPlaced) error {
	first, err := rest()
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return err
	}
	at, _ := slices.BinarySearchFunc(s.runs, first, func(r sortedRun, record PlacedRecord) int { return s.order(r.first, record) })
	s.runs = slices.Insert(s.runs, at, sortedRun{first: first, rest: rest})
	return nil
}

func (s sortedRuns) merged() iter.Seq2[PlacedRecord, error] {
	return func(yield func(PlacedRecord, error) bool) {
		for len(s.runs) > 0 {
			next := s.runs[0]
			s.runs = slices.Delete(s.runs, 0, 1)
			if !yield(next.first, nil) {
				return
			}
			if err := s.enter(next.rest); err != nil {
				yield(PlacedRecord{}, err)
				return
			}
		}
	}
}
