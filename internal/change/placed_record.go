package change

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"iter"
	"time"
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

func ParsePlacedRecord(line []byte) (PlacedRecord, error) {
	var told struct {
		At     string         `json:"at"`
		Seq    int64          `json:"seq"`
		Record jsontext.Value `json:"record"`
	}
	if err := jsonv2.Unmarshal(line, &told, jsontext.AllowDuplicateNames(true)); err != nil {
		return PlacedRecord{}, err
	}
	var at Instant
	if err := at.UnmarshalText([]byte(told.At)); err != nil {
		return PlacedRecord{}, err
	}
	if written := time.UnixMilli(int64(at)).UTC().Format(instantLayout); written != told.At {
		return PlacedRecord{}, fmt.Errorf("the time %q is not written as %q", told.At, written)
	}
	if told.Seq < 1 {
		return PlacedRecord{}, fmt.Errorf("the places are counted from 1, not %d", told.Seq)
	}
	var record struct {
		ID   *EventID `json:"id"`
		Kind *Kind    `json:"type"`
	}
	if err := jsonv2.Unmarshal(told.Record, &record, jsontext.AllowDuplicateNames(true)); err != nil {
		return PlacedRecord{}, err
	}
	if record.ID == nil || record.Kind == nil {
		return PlacedRecord{}, errors.New("a record has an id and a type")
	}
	return PlacedRecord{At: at, Seq: told.Seq, ID: *record.ID, Record: json.RawMessage(told.Record)}, nil
}
