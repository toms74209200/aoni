package change

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io"
	"iter"
	"slices"
)

func Handout(placed iter.Seq2[PlacedRecord, error], held int, open func() (io.ReadWriteCloser, error)) iter.Seq2[json.RawMessage, error] {
	byPlace := func(a, b PlacedRecord) int {
		return cmp.Or(cmp.Compare(a.At, b.At), cmp.Compare(a.Seq, b.Seq), cmp.Compare(a.ID, b.ID), bytes.Compare(a.Record, b.Record))
	}
	byID := func(a, b PlacedRecord) int {
		return cmp.Or(cmp.Compare(a.ID, b.ID), byPlace(a, b))
	}
	return func(yield func(json.RawMessage, error) bool) {
		ofEachID, err := parseSortedRuns(placed, byID, held, open)
		if err != nil {
			yield(nil, err)
			return
		}
		firsts := func(yield func(PlacedRecord, error) bool) {
			before := []EventID{}
			for record, err := range ofEachID.merged() {
				if err == nil && slices.Contains(before, record.ID) {
					continue
				}
				before = []EventID{record.ID}
				if !yield(record, err) {
					return
				}
			}
		}
		inPlace, err := parseSortedRuns(firsts, byPlace, held, open)
		if err != nil {
			yield(nil, err)
			return
		}
		for record, err := range inPlace.merged() {
			if !yield(record.Record, err) {
				return
			}
		}
	}
}
