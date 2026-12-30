//go:build small

package change

import (
	"bytes"
	"fmt"
	"io"
	"iter"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseArchiving(t *testing.T) {
	type listing struct{}
	type fetching struct{ Refs string }
	type pushing struct{ Arguments string }
	type replacing struct {
		Refs    int
		Archive string
	}
	type leftOut struct{ Ref, Why string }
	type failing struct{ Err string }
	tests := []struct {
		name    string
		remote  string
		at      time.Time
		lists   []GitRun
		fetches []GitRun
		tells   []GitRun
		makes   []GitRun
		pushes  []GitRun
		names   []string
		shown   map[string]string
		most    int
		want    []any
	}{
		{name: "when ParseArchiving with nothing on the remote then returns nothing", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{}}, most: 9, want: []any{listing{}}},
		{name: "when ParseArchiving with a remote that cannot be read then returns the failure alone", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitExited{Command: "ls-remote", Code: 128, Told: "no route"}}, most: 9, want: []any{listing{}, failing{"git ls-remote: exit status 128: no route"}}},
		{name: "when ParseArchiving with two refs of a month then returns what takes their place before it is pushed", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nc200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}, GitSucceeded{Printed: "c900000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-N\n"}}, fetches: []GitRun{GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/B commit c200000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}}, pushes: []GitRun{GitSucceeded{}}, names: []string{"N"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\nrefs/aoni/telemetry/2026-10/B\n"}, replacing{2, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/A:c100000000000000000000000000000000000000 --force-with-lease=refs/aoni/telemetry/2026-10/B:c200000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/A :refs/aoni/telemetry/2026-10/B]"}, listing{}}},
		{name: "when ParseArchiving with refs left after a push then returns what takes the place of them and of the archive before", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\n"}, GitSucceeded{Printed: "c200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\nc900000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-N\n"}, GitSucceeded{Printed: "c800000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-O\n"}}, fetches: []GitRun{GitSucceeded{}, GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\n"}, GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/B commit c200000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}, GitSucceeded{Printed: "c800000000000000000000000000000000000000"}}, pushes: []GitRun{GitSucceeded{}, GitSucceeded{}}, names: []string{"N", "O"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/A:c100000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/A]"}, listing{}, fetching{"refs/aoni/telemetry/2026-10/archive-N\nrefs/aoni/telemetry/2026-10/B\n"}, replacing{2, "refs/aoni/telemetry/2026-10/archive-O"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/archive-N:c900000000000000000000000000000000000000 --force-with-lease=refs/aoni/telemetry/2026-10/B:c200000000000000000000000000000000000000 origin c800000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-O :refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/B]"}, listing{}}},
		{name: "when ParseArchiving with a month the remote refuses then returns its failure after the next month was archived", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nc200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-11/A\n"}, GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nc200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-11/A\n"}, GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nc800000000000000000000000000000000000000\trefs/aoni/telemetry/2026-11/archive-O\n"}}, fetches: []GitRun{GitSucceeded{}, GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\n"}, GitSucceeded{Printed: "refs/aoni/telemetry/2026-11/A commit c200000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}, GitSucceeded{Printed: "c800000000000000000000000000000000000000"}}, pushes: []GitRun{GitExited{Command: "push", Code: 1, Told: "refused"}, GitSucceeded{}}, names: []string{"N", "O"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/A:c100000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/A]"}, listing{}, fetching{"refs/aoni/telemetry/2026-11/A\n"}, replacing{1, "refs/aoni/telemetry/2026-11/archive-O"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-11/A:c200000000000000000000000000000000000000 origin c800000000000000000000000000000000000000:refs/aoni/telemetry/2026-11/archive-O :refs/aoni/telemetry/2026-11/A]"}, listing{}, failing{"the month 2026-10: git push: exit status 1: refused"}}},
		{name: "when ParseArchiving with a ref that went on by the push then returns the month begun again with no failure", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\n"}, GitSucceeded{Printed: "c200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\n"}, GitSucceeded{Printed: "c800000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-O\n"}}, fetches: []GitRun{GitSucceeded{}, GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\n"}, GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c200000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}, GitSucceeded{Printed: "c800000000000000000000000000000000000000"}}, pushes: []GitRun{GitExited{Command: "push", Code: 1, Told: "refused"}, GitSucceeded{}}, names: []string{"N", "O"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/A:c100000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/A]"}, listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-O"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/A:c200000000000000000000000000000000000000 origin c800000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-O :refs/aoni/telemetry/2026-10/A]"}, listing{}}},
		{name: "when ParseArchiving with a month somebody else archived by the push then returns no failure", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\n"}, GitSucceeded{Printed: "c800000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-O\n"}}, fetches: []GitRun{GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}}, pushes: []GitRun{GitExited{Command: "push", Code: 1, Told: "refused"}}, names: []string{"N"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/A:c100000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/A]"}, listing{}}},
		{name: "when ParseArchiving with a ref that was gone by the fetch then returns the month begun again with no failure", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nc200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}, GitSucceeded{Printed: "c200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}, GitSucceeded{Printed: "c900000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-N\n"}}, fetches: []GitRun{GitExited{Command: "fetch", Code: 128, Told: "no such ref"}, GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/B commit c200000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}}, pushes: []GitRun{GitSucceeded{}}, names: []string{"N"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\nrefs/aoni/telemetry/2026-10/B\n"}, listing{}, fetching{"refs/aoni/telemetry/2026-10/B\n"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/B:c200000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/B]"}, listing{}}},
		{name: "when ParseArchiving with a month that failed and a remote that is lost after it then returns both", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\n"}, GitExited{Command: "ls-remote", Code: 128, Told: "no route"}}, fetches: []GitRun{GitExited{Command: "fetch", Code: 128, Told: "no such ref"}}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, listing{}, failing{"git ls-remote: exit status 128: no route\nthe month 2026-10: git fetch: exit status 128: no such ref"}}},
		{name: "when ParseArchiving with an archive that lacks a line then returns the failure pushing nothing", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\n"}, GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\n"}}, fetches: []GitRun{GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}}, names: []string{"N"}, shown: map[string]string{"c100000000000000000000000000000000000000\n": "blob b1 2\na\n\n"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, listing{}, failing{"the month 2026-10: the archive git kept lacks 1 of the lines it was made of"}}},
		{name: "when ParseArchiving with a ref at a file in a month that is begun again then returns it left out once and the others archived", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nb100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}, GitSucceeded{Printed: "c900000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-N\nb100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}, GitSucceeded{Printed: "c900000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-N\nb100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}}, fetches: []GitRun{GitSucceeded{}, GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/B blob b100000000000000000000000000000000000000\n"}, GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/archive-N commit c900000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/B blob b100000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}}, pushes: []GitRun{GitSucceeded{}}, names: []string{"N"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\nrefs/aoni/telemetry/2026-10/B\n"}, leftOut{"refs/aoni/telemetry/2026-10/B", "it points at no commit"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/A:c100000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/A]"}, listing{}, fetching{"refs/aoni/telemetry/2026-10/archive-N\nrefs/aoni/telemetry/2026-10/B\n"}, listing{}}},
		{name: "when ParseArchiving with a month the remote refuses at first and a ref at a file left in it then returns no failure", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nb100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}, GitSucceeded{Printed: "c800000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-O\nb100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}, GitSucceeded{Printed: "c800000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-O\nb100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}}, fetches: []GitRun{GitSucceeded{}, GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/B blob b100000000000000000000000000000000000000\n"}, GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/archive-O commit c800000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/B blob b100000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}}, pushes: []GitRun{GitExited{Command: "push", Code: 1, Told: "refused"}}, names: []string{"N"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\nrefs/aoni/telemetry/2026-10/B\n"}, leftOut{"refs/aoni/telemetry/2026-10/B", "it points at no commit"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/A:c100000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/A]"}, listing{}, fetching{"refs/aoni/telemetry/2026-10/archive-O\nrefs/aoni/telemetry/2026-10/B\n"}, listing{}}},
		{name: "when ParseArchiving with a ref at a file alone then returns it left out making no archive", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "b100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}, GitSucceeded{Printed: "b100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}}, fetches: []GitRun{GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/B blob b100000000000000000000000000000000000000\n"}}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/B\n"}, leftOut{"refs/aoni/telemetry/2026-10/B", "it points at no commit"}, listing{}}},
		{name: "when ParseArchiving with two archives then returns the one that takes their place", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-A\nc200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-B\n"}, GitSucceeded{Printed: "c900000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/archive-N\n"}}, fetches: []GitRun{GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/archive-A commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/archive-B commit c200000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}}, pushes: []GitRun{GitSucceeded{}}, names: []string{"N"}, most: 9, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/archive-A\nrefs/aoni/telemetry/2026-10/archive-B\n"}, replacing{2, "refs/aoni/telemetry/2026-10/archive-N"}, pushing{"[--force-with-lease=refs/aoni/telemetry/2026-10/archive-A:c100000000000000000000000000000000000000 --force-with-lease=refs/aoni/telemetry/2026-10/archive-B:c200000000000000000000000000000000000000 origin c900000000000000000000000000000000000000:refs/aoni/telemetry/2026-10/archive-N :refs/aoni/telemetry/2026-10/archive-A :refs/aoni/telemetry/2026-10/archive-B]"}, listing{}}},
		{name: "when ParseArchiving with a taker that ends before the push then returns pushing nothing", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\n"}}, fetches: []GitRun{GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\n"}}, makes: []GitRun{GitSucceeded{Printed: "c900000000000000000000000000000000000000"}}, names: []string{"N"}, most: 1, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, replacing{1, "refs/aoni/telemetry/2026-10/archive-N"}}},
		{name: "when ParseArchiving with a taker of the first ref left out alone then returns it making no archive", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nb100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/B\n"}}, fetches: []GitRun{GitSucceeded{}}, tells: []GitRun{GitSucceeded{Printed: "refs/aoni/telemetry/2026-10/A commit c100000000000000000000000000000000000000\nrefs/aoni/telemetry/2026-10/B blob b100000000000000000000000000000000000000\n"}}, most: 1, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\nrefs/aoni/telemetry/2026-10/B\n"}, leftOut{"refs/aoni/telemetry/2026-10/B", "it points at no commit"}}},
		{name: "when ParseArchiving with a taker of the first failure alone then returns it", remote: "origin", at: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), lists: []GitRun{GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nc200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-11/A\n"}, GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nc200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-11/A\n"}, GitSucceeded{Printed: "c100000000000000000000000000000000000000\trefs/aoni/telemetry/2026-10/A\nc200000000000000000000000000000000000000\trefs/aoni/telemetry/2026-11/A\n"}}, fetches: []GitRun{GitExited{Command: "fetch", Code: 128, Told: "no such ref"}, GitExited{Command: "fetch", Code: 128, Told: "no such ref"}}, most: 1, want: []any{listing{}, fetching{"refs/aoni/telemetry/2026-10/A\n"}, listing{}, fetching{"refs/aoni/telemetry/2026-11/A\n"}, listing{}, failing{"the month 2026-10: git fetch: exit status 128: no such ref"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []any{}
			lists, stopLists := iter.Pull(slices.Values(tt.lists))
			defer stopLists()
			fetches, stopFetches := iter.Pull(slices.Values(tt.fetches))
			defer stopFetches()
			tells, stopTells := iter.Pull(slices.Values(tt.tells))
			defer stopTells()
			makes, stopMakes := iter.Pull(slices.Values(tt.makes))
			defer stopMakes()
			pushes, stopPushes := iter.Pull(slices.Values(tt.pushes))
			defer stopPushes()
			names, stopNames := iter.Pull(slices.Values(tt.names))
			defer stopNames()
			list := func() GitRun {
				got = append(got, listing{})
				listed, _ := lists()
				return listed
			}
			fetch := func(refs string) GitRun {
				got = append(got, fetching{refs})
				fetched, _ := fetches()
				return fetched
			}
			tell := func(string) GitRun {
				told, _ := tells()
				return told
			}
			show := func(commits string) (io.Reader, error) { return strings.NewReader(tt.shown[commits]), nil }
			open := func() (io.ReadWriteCloser, error) {
				return struct {
					io.ReadWriter
					io.Closer
				}{&bytes.Buffer{}, io.NopCloser(nil)}, nil
			}
			commit := func(io.Reader) GitRun {
				made, _ := makes()
				return made
			}
			replace := func(arguments []string) GitRun {
				got = append(got, pushing{fmt.Sprint(arguments)})
				pushed, _ := pushes()
				return pushed
			}
			name := func() string {
				next, _ := names()
				return next
			}

			taken := []Archiving{}
			for step := range ParseArchiving(tt.remote, tt.at, list, fetch, tell, show, open, commit, replace, name) {
				switch s := step.(type) {
				case Replacing:
					got = append(got, replacing{len(s.Refs), s.Archive.Name})
				case LeftOut:
					got = append(got, leftOut{s.Ref, s.Why.Error()})
				case ArchivingFailed:
					got = append(got, failing{s.Err.Error()})
				}
				taken = append(taken, step)
				if len(taken) == tt.most {
					break
				}
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
