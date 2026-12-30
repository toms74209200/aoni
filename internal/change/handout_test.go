//go:build small

package change

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"testing/quick"
)

func TestHandout(t *testing.T) {
	tests := []struct {
		name    string
		placed  []PlacedRecord
		failing error
		held    int
		openErr error
		most    int
		want    []string
	}{
		{name: "when Handout with nothing then returns nothing", held: 1, most: 9, want: []string{}},
		{name: "when Handout with records out of order then returns them by time then by place then by id", placed: []PlacedRecord{
			{At: 4, Seq: 10, ID: "A", Record: []byte("4 10 A")}, {At: 4, Seq: 9, ID: "C", Record: []byte("4 9 C")}, {At: 3, Seq: 11, ID: "F", Record: []byte("3 11 F")},
			{At: 4, Seq: 9, ID: "B", Record: []byte("4 9 B")}, {At: 4, Seq: 2, ID: "E", Record: []byte("4 2 E")}, {At: 5, Seq: 1, ID: "D", Record: []byte("5 1 D")},
		}, held: 7, most: 9, want: []string{"3 11 F", "4 2 E", "4 9 B", "4 9 C", "4 10 A", "5 1 D"}},
		{name: "when Handout with an id told in several places then returns the record of the first of them", placed: []PlacedRecord{
			{At: 5, Seq: 1, ID: "A", Record: []byte("last")}, {At: 4, Seq: 2, ID: "A", Record: []byte("next")}, {At: 4, Seq: 1, ID: "A", Record: []byte("first")},
		}, held: 1, most: 9, want: []string{"first"}},
		{name: "when Handout with two records of one place and one id then returns the one whose text comes first", placed: []PlacedRecord{
			{At: 4, Seq: 1, ID: "A", Record: []byte("b")}, {At: 4, Seq: 1, ID: "A", Record: []byte("a")},
		}, held: 1, most: 9, want: []string{"a"}},
		{name: "when Handout with a record that cannot be told then returns the error alone", placed: []PlacedRecord{{ID: "A", Record: []byte("a")}}, failing: errors.New("no record"), held: 1, most: 9, want: []string{"no record"}},
		{name: "when Handout with a run that cannot be kept then returns the error alone", placed: []PlacedRecord{{ID: "A", Record: []byte("a")}}, held: 1, openErr: errors.New("disk full"), most: 9, want: []string{"cannot put the telemetry in order: disk full"}},
		{name: "when Handout with a taker of the first alone then returns it", placed: []PlacedRecord{{At: 2, ID: "A", Record: []byte("a")}, {At: 1, ID: "B", Record: []byte("b")}, {At: 3, ID: "C", Record: []byte("c")}}, held: 1, most: 1, want: []string{"b"}},
		{name: "when Handout with few enough records to hold then returns them keeping none", placed: []PlacedRecord{{ID: "A", Record: []byte("a")}}, held: 2, openErr: errors.New("disk full"), most: 9, want: []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			placed := func(yield func(PlacedRecord, error) bool) {
				for _, record := range tt.placed {
					if !yield(record, nil) {
						return
					}
				}
				if tt.failing != nil {
					yield(PlacedRecord{}, tt.failing)
				}
			}
			open := func() (io.ReadWriteCloser, error) {
				return struct {
					io.ReadWriter
					io.Closer
				}{&bytes.Buffer{}, io.NopCloser(nil)}, tt.openErr
			}

			got := []string{}
			for record, err := range Handout(placed, tt.held, open) {
				told := string(record)
				if err != nil {
					told = err.Error()
				}
				got = append(got, told)
				if len(got) == tt.most {
					break
				}
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHandoutWithFilesThatFail(t *testing.T) {
	tests := []struct {
		name   string
		placed []PlacedRecord
		held   int
		writes io.Writer
		reads  int64
		then   io.Reader
		closer io.Closer
		want   []string
	}{
		{name: "when Handout with a file that cannot be written then returns why once", placed: []PlacedRecord{{ID: "A", Record: bytes.Repeat([]byte("a"), 8<<10)}, {ID: "B", Record: bytes.Repeat([]byte("b"), 8<<10)}}, held: 16 << 10, writes: (*os.File)(nil), closer: io.NopCloser(nil), then: strings.NewReader(""), want: []string{"cannot put the telemetry in order: invalid argument"}},
		{name: "when Handout with a file that cannot be read again then returns the error alone", placed: []PlacedRecord{{ID: "A", Record: []byte("a")}}, held: 1, writes: io.Discard, then: iotest.ErrReader(errors.New("disk failure")), closer: io.NopCloser(nil), want: []string{"disk failure"}},
		{name: "when Handout with a file that cannot be read on then returns the error without the records", placed: []PlacedRecord{{ID: "A", Record: []byte("a")}, {ID: "B", Record: bytes.Repeat([]byte("b"), 8<<10)}}, held: 8 << 10, writes: io.Discard, reads: 1 << 10, then: iotest.ErrReader(errors.New("disk failure")), closer: io.NopCloser(nil), want: []string{"disk failure"}},
		{name: "when Handout with a file that ends within a record then returns an error without the records", placed: []PlacedRecord{{ID: "A", Record: []byte("a")}, {ID: "B", Record: bytes.Repeat([]byte("b"), 8<<10)}}, held: 8 << 10, writes: io.Discard, reads: 1 << 10, then: strings.NewReader(""), closer: io.NopCloser(nil), want: []string{"unexpected EOF"}},
		{name: "when Handout with a file that cannot be closed after its last record then returns the error without the records", placed: []PlacedRecord{{ID: "A", Record: []byte("a")}}, held: 1, writes: io.Discard, reads: 1 << 10, then: strings.NewReader(""), closer: (*os.File)(nil), want: []string{"invalid argument"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []string{}
			for record, err := range Handout(func(yield func(PlacedRecord, error) bool) {
				for _, record := range tt.placed {
					if !yield(record, nil) {
						return
					}
				}
			}, tt.held, func() (io.ReadWriteCloser, error) {
				written := &bytes.Buffer{}
				return struct {
					io.Reader
					io.Writer
					io.Closer
				}{io.MultiReader(io.LimitReader(written, tt.reads), tt.then), io.MultiWriter(tt.writes, written), tt.closer}, nil
			}) {
				got = append(got, fmt.Sprint(err, string(record)))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHandoutLaws(t *testing.T) {
	tests := []struct {
		name  string
		times []Instant
		seqs  []int64
		ids   []EventID
		texts []json.RawMessage
		law   func(handout func(placed []PlacedRecord, held uint8) []string, placed []PlacedRecord, one, other uint8) bool
	}{
		{name: "when Handout with any size of the runs held then returns the same", times: []Instant{1, 2, 3}, seqs: []int64{1, 2}, ids: []EventID{"A", "B", "C", "D"}, texts: []json.RawMessage{[]byte("a"), []byte("bb")}, law: func(handout func([]PlacedRecord, uint8) []string, placed []PlacedRecord, one, other uint8) bool {
			return slices.Equal(handout(placed, one), handout(placed, other))
		}},
		{name: "when Handout with records that arrived in another order then returns the same", times: []Instant{1, 2, 3}, seqs: []int64{1, 2}, ids: []EventID{"A", "B", "C", "D"}, texts: []json.RawMessage{[]byte("a"), []byte("bb")}, law: func(handout func([]PlacedRecord, uint8) []string, placed []PlacedRecord, one, other uint8) bool {
			cut := int(other) % (len(placed) + 1)
			arrived := slices.Concat(placed[cut:], placed[:cut])
			slices.Reverse(arrived[cut:])
			return slices.Equal(handout(arrived, one), handout(placed, one))
		}},
		{name: "when Handout with records received again and again then returns what it does with each once", times: []Instant{1, 2, 3}, seqs: []int64{1, 2}, ids: []EventID{"A", "B", "C", "D"}, texts: []json.RawMessage{[]byte("a"), []byte("bb")}, law: func(handout func([]PlacedRecord, uint8) []string, placed []PlacedRecord, one, other uint8) bool {
			cut := int(other) % (len(placed) + 1)
			return slices.Equal(handout(slices.Concat(placed[cut:], placed, placed[:cut]), one), handout(placed, one))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handout := func(placed []PlacedRecord, held uint8) []string {
				told := []string{}
				for record, err := range Handout(func(yield func(PlacedRecord, error) bool) {
					for _, record := range placed {
						if !yield(record, nil) {
							return
						}
					}
				}, int(held), func() (io.ReadWriteCloser, error) {
					return struct {
						io.ReadWriter
						io.Closer
					}{&bytes.Buffer{}, io.NopCloser(nil)}, nil
				}) {
					told = append(told, fmt.Sprint(string(record), err))
				}
				return told
			}
			property := func(seeds []struct{ At, Seq, ID, Text uint8 }, one, other uint8) bool {
				placed := []PlacedRecord{}
				for _, seed := range seeds {
					placed = append(placed, PlacedRecord{At: tt.times[int(seed.At)%len(tt.times)], Seq: tt.seqs[int(seed.Seq)%len(tt.seqs)], ID: tt.ids[int(seed.ID)%len(tt.ids)], Record: tt.texts[int(seed.Text)%len(tt.texts)]})
				}
				return tt.law(handout, placed, one, other)
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}
