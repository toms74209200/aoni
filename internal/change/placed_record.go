package change

import (
	"encoding/json"
	"iter"
)

type PlacedRecord struct {
	At     Instant         `json:"at"`
	Seq    int64           `json:"seq"`
	ID     EventID         `json:"-"`
	Record json.RawMessage `json:"record"`
}

func (h History) Placed() iter.Seq2[PlacedRecord, error] {
	return func(yield func(PlacedRecord, error) bool) {
		for index, record := range h.Records {
			told, err := json.Marshal(record)
			if !yield(PlacedRecord{At: record.What.Happened(), Seq: int64(index) + 1, ID: record.ID, Record: told}, err) {
				return
			}
		}
	}
}
