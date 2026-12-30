//go:build small

package change

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestParseArchive(t *testing.T) {
	type file struct {
		Content io.Reader
		Err     error
	}
	files := func(of []file) iter.Seq2[Blob, error] {
		return func(yield func(Blob, error) bool) {
			for _, f := range of {
				if !yield(Blob{Content: f.Content}, f.Err) {
					return
				}
			}
		}
	}
	tests := []struct {
		name     string
		parents  []CommitRef
		archives []file
		clones   []file
		at       time.Time
		want     string
		held     []string
		wantErr  string
	}{
		{name: "when ParseArchive with files of clones then returns each different line in one file with a line break after each", clones: []file{{Content: strings.NewReader("a\nb\na")}, {Content: strings.NewReader("b\n\nc")}, {Content: strings.NewReader("")}}, at: time.Date(2027, 1, 1, 8, 59, 59, 0, time.FixedZone("JST", 9*60*60)), want: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nM 100644 inline 31/0001.jsonl\ndata 7\na\nb\n\nc\n\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n", held: []string{"a", "b", "", "c"}, wantErr: "<nil>"},
		{name: "when ParseArchive with files of archives then returns those with no line of another as they were and the other lines with those of the clones", parents: []CommitRef{{Commit: "c1"}, {Commit: "c2"}, {Commit: "c1"}, {Commit: "c3"}}, archives: []file{{Content: strings.NewReader("a\nb")}, {Content: strings.NewReader("b\nc\n")}, {Content: strings.NewReader("d\nd\n")}, {Content: strings.NewReader("e\n")}}, clones: []file{{Content: strings.NewReader("a\nf\n")}}, at: time.Unix(1798761599, 0), want: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 18\nArchive telemetry\n\nfrom c1\nmerge c2\nmerge c3\ndeleteall\nM 100644 inline 31/0001.jsonl\ndata 3\na\nb\nM 100644 inline 31/0002.jsonl\ndata 2\ne\n\nM 100644 inline 31/0003.jsonl\ndata 6\nc\nd\nf\n\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n", held: []string{"a", "b", "c", "d", "e", "f"}, wantErr: "<nil>"},
		{name: "when ParseArchive with lines of 1 MB in all then returns them in one file and those after in another", clones: []file{{Content: strings.NewReader(strings.Repeat("a", 499_999) + "\n" + strings.Repeat("b", 499_999) + "\nc\n")}}, at: time.Unix(1798761599, 0), want: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nM 100644 inline 31/0001.jsonl\ndata 1000000\n" + strings.Repeat("a", 499_999) + "\n" + strings.Repeat("b", 499_999) + "\n\nM 100644 inline 31/0002.jsonl\ndata 2\nc\n\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n", held: []string{strings.Repeat("a", 499_999), strings.Repeat("b", 499_999), "c"}, wantErr: "<nil>"},
		{name: "when ParseArchive with a line longer than 1 MB then returns it in a file of its own", clones: []file{{Content: strings.NewReader("a\n" + strings.Repeat("b", 1_000_000) + "\nc\n")}}, at: time.Unix(1798761599, 0), want: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nM 100644 inline 31/0001.jsonl\ndata 2\na\n\nM 100644 inline 31/0002.jsonl\ndata 1000001\n" + strings.Repeat("b", 1_000_000) + "\n\nM 100644 inline 31/0003.jsonl\ndata 2\nc\n\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n", held: []string{"a", strings.Repeat("b", 1_000_000), "c"}, wantErr: "<nil>"},
		{name: "when ParseArchive with a first line longer than 1 MB then returns no file before it", clones: []file{{Content: strings.NewReader(strings.Repeat("b", 1_000_000) + "\nc\n")}}, at: time.Unix(1798761599, 0), want: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nM 100644 inline 31/0001.jsonl\ndata 1000001\n" + strings.Repeat("b", 1_000_000) + "\n\nM 100644 inline 31/0002.jsonl\ndata 2\nc\n\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n", held: []string{strings.Repeat("b", 1_000_000), "c"}, wantErr: "<nil>"},
		{name: "when ParseArchive with no file then returns an archive with none", at: time.Unix(1798761599, 0), want: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n", held: []string{}, wantErr: "<nil>"},
		{name: "when ParseArchive with a file that git does not tell then returns the error with no end to the archive", archives: []file{{Content: strings.NewReader("a\n")}, {Err: errors.New("exit status 128")}}, at: time.Unix(1798761599, 0), want: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nM 100644 inline 31/0001.jsonl\ndata 2\na\n\n", held: []string{}, wantErr: "exit status 128"},
		{name: "when ParseArchive with a file that cannot be read on then returns the error with no end to the archive", clones: []file{{Content: io.MultiReader(strings.NewReader("a\n"), iotest.ErrReader(errors.New("exit status 128")))}}, at: time.Unix(1798761599, 0), want: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 1798761599 +0000\ndata 18\nArchive telemetry\n\ndeleteall\n", held: []string{}, wantErr: "exit status 128"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stream bytes.Buffer
			want := map[SharedLine]struct{}{}
			for _, line := range tt.held {
				want[sha256.Sum256([]byte(line))] = struct{}{}
			}

			got, err := ParseArchive(tt.parents, files(tt.archives), files(tt.clones), tt.at, &stream)

			if fmt.Sprint(err) != tt.wantErr || stream.String() != tt.want || !maps.Equal(got, want) {
				t.Errorf("got %.900q with %d lines, %v, want %.900q with %d lines, %s", stream.String(), len(got), err, tt.want, len(want), tt.wantErr)
			}
		})
	}
}

func TestParseArchiveToAFullDisk(t *testing.T) {
	tests := []struct {
		name     string
		archives string
		clones   string
		room     int
		largest  int
		full     error
	}{
		{name: "when ParseArchive with no room for the head of the archive then returns the error", room: 0, largest: 2_000_000, full: errors.New("no space left on device")},
		{name: "when ParseArchive with no room for a file of an archive before then returns the error", archives: "a\n", room: 1, largest: 2_000_000, full: errors.New("no space left on device")},
		{name: "when ParseArchive with no room for a file that is full then returns the error", clones: strings.Repeat("a", 999_999) + "\nb\n", room: 2, largest: 2_000_000, full: errors.New("no space left on device")},
		{name: "when ParseArchive with no room for the last file then returns the error", clones: "a\n", room: 2, largest: 2_000_000, full: errors.New("no space left on device")},
		{name: "when ParseArchive with no room for the end of the archive then returns the error", clones: "a\n", room: 3, largest: 2_000_000, full: errors.New("no space left on device")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream, disk := io.Pipe()
			go func() {
				buffer := make([]byte, tt.largest)
				for range tt.room {
					if _, err := stream.Read(buffer); err != nil {
						t.Error(err)
					}
				}
				stream.CloseWithError(tt.full)
			}()

			got, err := ParseArchive(nil, func(yield func(Blob, error) bool) { yield(Blob{Content: strings.NewReader(tt.archives)}, nil) }, func(yield func(Blob, error) bool) { yield(Blob{Content: strings.NewReader(tt.clones)}, nil) }, time.Time{}, disk)

			if got != nil || !errors.Is(err, tt.full) {
				t.Errorf("got %d lines, %v, want %v", len(got), err, tt.full)
			}
		})
	}
}
