//go:build small

package change

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestParseReplacing(t *testing.T) {
	tests := []struct {
		name      string
		month     MonthRefs
		archive   string
		at        time.Time
		shown     map[string]string
		unshown   map[string]error
		broken    map[string]error
		openErr   error
		closer    io.Closer
		made      GitRun
		want      Replacing
		wantErr   string
		wantGiven string
	}{
		{name: "when ParseReplacing with an archive that holds every line then returns the refs it takes the place of", at: time.Unix(0, 0), month: MonthRefs{Archives: []CommitRef{{Name: "refs/A", Commit: "c1"}}, Clones: []CommitRef{{Name: "refs/B", Commit: "c2"}, {Name: "refs/C", Commit: "c3"}}}, archive: "refs/N", shown: map[string]string{"c1\n": "blob b1 2\na\n\n", "c2\nc3\n": "blob b2 2\nb\n\nblob b3 1\na\n", "c900000000000000000000000000000000000000\n": "blob b1 2\na\n\nblob b2 2\nb\n\n"}, made: GitSucceeded{Printed: "c900000000000000000000000000000000000000\n"}, want: Replacing{Refs: []CommitRef{{Name: "refs/A", Commit: "c1"}, {Name: "refs/B", Commit: "c2"}, {Name: "refs/C", Commit: "c3"}}, Archive: CommitRef{Name: "refs/N", Commit: "c900000000000000000000000000000000000000"}}, wantErr: "<nil>", wantGiven: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 0 +0000\ndata 18\nArchive telemetry\n\nfrom c1\ndeleteall\nM 100644 inline 01/0001.jsonl\ndata 2\na\n\nM 100644 inline 01/0002.jsonl\ndata 2\nb\n\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n"},
		{name: "when ParseReplacing with an archive git kept without a line then returns an error", at: time.Unix(0, 0), month: MonthRefs{Clones: []CommitRef{{Name: "refs/B", Commit: "c2"}}}, shown: map[string]string{"c2\n": "blob b2 4\na\nb\n\n", "c900000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, made: GitSucceeded{Printed: "c900000000000000000000000000000000000000\n"}, wantErr: "the archive git kept lacks 1 of the lines it was made of", wantGiven: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 0 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nM 100644 inline 01/0001.jsonl\ndata 4\na\nb\n\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n"},
		{name: "when ParseReplacing with an archive that cannot be read again then returns the error", at: time.Unix(0, 0), month: MonthRefs{}, unshown: map[string]error{"c900000000000000000000000000000000000000\n": errors.New("no git")}, made: GitSucceeded{Printed: "c900000000000000000000000000000000000000\n"}, wantErr: "no git", wantGiven: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 0 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n"},
		{name: "when ParseReplacing with an archive that cannot be read to its end then returns the error", at: time.Unix(0, 0), month: MonthRefs{}, broken: map[string]error{"c900000000000000000000000000000000000000\n": errors.New("exit status 128")}, made: GitSucceeded{Printed: "c900000000000000000000000000000000000000\n"}, wantErr: `git told an object no further than "": exit status 128`, wantGiven: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 0 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n"},
		{name: "when ParseReplacing with a git that makes no commit then returns the error", at: time.Unix(0, 0), month: MonthRefs{}, made: GitExited{Command: "fast-import", Code: 1, Told: "disk full"}, wantErr: "git fast-import: exit status 1: disk full", wantGiven: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 0 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n"},
		{name: "when ParseReplacing with a git that tells no commit then returns the error", at: time.Unix(0, 0), month: MonthRefs{}, made: GitSucceeded{Printed: "done\n"}, wantErr: `git told no commit of the archive: "done" is not a hex object id of 40 or 64 digits`, wantGiven: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 0 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n"},
		{name: "when ParseReplacing with a place for the archive that cannot be closed then returns the error", at: time.Unix(0, 0), month: MonthRefs{}, closer: (*os.File)(nil), made: GitSucceeded{Printed: "c900000000000000000000000000000000000000\n"}, wantErr: "invalid argument", wantGiven: "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> 0 +0000\ndata 18\nArchive telemetry\n\ndeleteall\nget-mark :1\nreset refs/aoni/archiving\n\ndone\n"},
		{name: "when ParseReplacing with refs that cannot be read to their end then returns the error making nothing", at: time.Unix(0, 0), month: MonthRefs{Clones: []CommitRef{{Name: "refs/B", Commit: "c2"}}}, broken: map[string]error{"c2\n": errors.New("exit status 128")}, wantErr: `git told an object no further than "": exit status 128`},
		{name: "when ParseReplacing with archives that cannot be read then returns the error making nothing", at: time.Unix(0, 0), month: MonthRefs{Archives: []CommitRef{{Name: "refs/A", Commit: "c1"}}}, unshown: map[string]error{"c1\n": errors.New("no git")}, wantErr: "no git"},
		{name: "when ParseReplacing with clones that cannot be read then returns the error making nothing", at: time.Unix(0, 0), month: MonthRefs{Clones: []CommitRef{{Name: "refs/B", Commit: "c2"}}}, unshown: map[string]error{"c2\n": errors.New("no git")}, wantErr: "no git"},
		{name: "when ParseReplacing with no place for the archive then returns the error making nothing", at: time.Unix(0, 0), month: MonthRefs{}, openErr: errors.New("read-only file system"), wantErr: "read-only file system"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var given string
			show := func(commits string) (io.Reader, error) {
				if err := tt.broken[commits]; err != nil {
					return iotest.ErrReader(err), nil
				}
				return strings.NewReader(tt.shown[commits]), tt.unshown[commits]
			}
			open := func() (io.ReadWriteCloser, error) {
				return struct {
					io.ReadWriter
					io.Closer
				}{&bytes.Buffer{}, cmp.Or[io.Closer](tt.closer, io.NopCloser(nil))}, tt.openErr
			}
			commit := func(stream io.Reader) GitRun {
				content, err := io.ReadAll(stream)
				if err != nil {
					t.Fatal(err)
				}
				given = string(content)
				return tt.made
			}

			got, err := ParseReplacing(tt.month, tt.archive, tt.at, show, open, commit)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr || given != tt.wantGiven {
				t.Errorf("got %+v, %v giving %q, want %+v, %s giving %q", got, err, given, tt.want, tt.wantErr, tt.wantGiven)
			}
		})
	}
}

func TestParseReplacingOfManyRefs(t *testing.T) {
	tests := []struct {
		name         string
		archives     int
		clones       int
		made         string
		wantArchives int
		wantClones   int
	}{
		{name: "when ParseReplacing with as many refs as one push takes then returns them all", archives: 1, clones: 499, made: "c900000000000000000000000000000000000000", wantArchives: 1, wantClones: 499},
		{name: "when ParseReplacing with more refs than one push takes then returns the archives with the first of the clones", archives: 2, clones: 1200, made: "c900000000000000000000000000000000000000", wantArchives: 2, wantClones: 498},
		{name: "when ParseReplacing with more archives than one push takes then returns the first of them", archives: 501, clones: 1, made: "c900000000000000000000000000000000000000", wantArchives: 500, wantClones: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var month MonthRefs
			for index := range tt.archives {
				month.Archives = append(month.Archives, CommitRef{Name: fmt.Sprint(tt.name, index), Commit: CommitID(fmt.Sprint(index))})
			}
			for index := range tt.clones {
				month.Clones = append(month.Clones, CommitRef{Name: fmt.Sprint(tt.made, index), Commit: CommitID(fmt.Sprint(index))})
			}
			asked := []int{}
			show := func(commits string) (io.Reader, error) {
				asked = append(asked, len(slices.Collect(strings.Lines(commits))))
				return &bytes.Buffer{}, nil
			}
			open := func() (io.ReadWriteCloser, error) {
				return struct {
					io.ReadWriter
					io.Closer
				}{&bytes.Buffer{}, io.NopCloser(nil)}, nil
			}

			got, err := ParseReplacing(month, tt.name, time.Time{}, show, open, func(io.Reader) GitRun { return GitSucceeded{Printed: tt.made} })

			want := slices.Concat(month.Archives[:tt.wantArchives], month.Clones[:tt.wantClones])
			if err != nil || !slices.Equal(got.Refs, want) || !slices.Equal(asked, []int{tt.wantArchives, tt.wantClones, 1}) {
				t.Errorf("got %d refs reading %d, %v, want %d", len(got.Refs), asked, err, len(want))
			}
		})
	}
}

func TestPush(t *testing.T) {
	tests := []struct {
		name      string
		replacing Replacing
		remote    string
		want      []string
	}{
		{name: "when Push with refs to replace then returns the archive with each deletion under the condition that the ref is as it was read", replacing: Replacing{Refs: []CommitRef{{Name: "refs/A", Commit: "c1"}, {Name: "refs/B", Commit: "c2"}}, Archive: CommitRef{Name: "refs/N", Commit: "c9"}}, remote: "origin", want: []string{"--force-with-lease=refs/A:c1", "--force-with-lease=refs/B:c2", "origin", "c9:refs/N", ":refs/A", ":refs/B"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.replacing.Push(tt.remote); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
