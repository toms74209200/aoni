package change

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
)

//sumtype:decl
type Sending interface {
	sending()
}

type NothingNew struct{}

type Batch struct {
	Lines []byte
	Holds []Delivery
}

func (NothingNew) sending() {}
func (Batch) sending()      {}

func ParseSending(sent LastSending, since Instant, recorded []Event) (Sending, error) {
	delivered := []Delivery{}
	switch last := sent.(type) {
	case NothingSent:
	case SentLast:
		delivered = last.Holds
	}
	records := ParseHistory(recorded).Records
	places := map[EventID]int64{}
	for index, record := range records {
		places[record.ID] = int64(index) + 1
	}
	var lines bytes.Buffer
	writing := json.NewEncoder(&lines)
	for placed, err := range (History{Records: records}).Placed() {
		if err == nil && (placed.At < since || slices.ContainsFunc(delivered, func(d Delivery) bool { return placed.At >= d.Since && placed.Seq <= places[d.Through] })) {
			continue
		}
		if err := cmp.Or(err, writing.Encode(placed)); err != nil {
			return nil, err
		}
	}
	if lines.Len() == 0 {
		return NothingNew{}, nil
	}
	batch := Batch{Lines: lines.Bytes(), Holds: []Delivery{{Since: since, Through: records[len(records)-1].ID}}}
	for _, d := range delivered {
		if d.Since < since && places[d.Through] > 0 {
			batch.Holds = append(batch.Holds, d)
		}
	}
	return batch, nil
}
