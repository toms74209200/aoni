//go:build small

package change

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParseObjects(t *testing.T) {
	tests := []struct {
		name    string
		printed string
		failing error
		most    int
		want    []string
	}{
		{name: "when ParseObjects with nothing then returns nothing", failing: io.EOF, most: 9, want: []string{}},
		{name: "when ParseObjects with objects of each kind then returns them in their order with the content of the blobs", printed: "commit c100000000000000000000000000000000000000 4\ntree\ntree t1 3\na\nb\ntag t2 1\nt\nblob b1 4\nx\ny\n\nblob b2 0\n\nblob b3 2\nzz\n", failing: io.EOF, most: 9, want: []string{"change.CommitObject {c100000000000000000000000000000000000000}\n", "change.OtherObject {}\n", "change.OtherObject {}\n", "change.Blob \"x\\ny\\n\"\n", "change.Blob \"\"\n", "change.Blob \"zz\"\n"}},
		{name: "when ParseObjects with a taker of the first alone then returns it", printed: "blob b1 1\nx\nblob b2 1\ny\n", failing: io.EOF, most: 1, want: []string{"change.Blob \"x\"\n"}},
		{name: "when ParseObjects with an object git does not have then returns it as none between the others", printed: "blob b1 1\nx\na b:c missing\nblob b3 1\ny\n", failing: io.EOF, most: 9, want: []string{"change.Blob \"x\"\n", "change.NoObject {}\n", "change.Blob \"y\"\n"}},
		{name: "when ParseObjects with a taker of an object git does not have alone then returns it", printed: "b2 missing\nblob b1 1\nx\n", failing: io.EOF, most: 1, want: []string{"change.NoObject {}\n"}},
		{name: "when ParseObjects with a line that tells no object then returns the error after those before it", printed: "blob b1 1\nx\nb2 ambiguous\n", failing: io.EOF, most: 9, want: []string{"change.Blob \"x\"\n", `git told no object with "b2 ambiguous"`}},
		{name: "when ParseObjects with a commit of no object id then returns the error after those before it", printed: "blob b1 1\nx\ncommit x1 1\nz\n", failing: io.EOF, most: 9, want: []string{"change.Blob \"x\"\n", `git told no commit: "x1" is not a hex object id of 40 or 64 digits`}},
		{name: "when ParseObjects with a blob that ends early then returns the error after what there is of it", printed: "blob b1 3\nx\n", failing: io.EOF, most: 9, want: []string{"change.Blob \"x\\n\"\n", `git told the object "b1" in part: EOF`}},
		{name: "when ParseObjects with a header that ends early then returns the error", printed: "blob b1", failing: io.EOF, most: 9, want: []string{`git told an object no further than "blob b1": EOF`}},
		{name: "when ParseObjects with a git that failed after an object then returns the failure after the object", printed: "blob b1 1\nx\n", failing: errors.New("exit status 128"), most: 9, want: []string{"change.Blob \"x\"\n", `git told an object no further than "": exit status 128`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []string{}
			for object, err := range ParseObjects(io.MultiReader(strings.NewReader(tt.printed), iotest.ErrReader(tt.failing))) {
				if err != nil {
					got = append(got, err.Error())
					continue
				}
				switch o := object.(type) {
				case Blob:
					content, err := io.ReadAll(o.Content)
					if err != nil {
						t.Error(err)
					}
					got = append(got, fmt.Sprintln(reflect.TypeOf(o), strconv.Quote(string(content))))
				case CommitObject, OtherObject, NoObject:
					got = append(got, fmt.Sprintln(reflect.TypeOf(o), o))
				}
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

func TestParseObjectsWithoutReadingTheBlobs(t *testing.T) {
	tests := []struct {
		name    string
		printed string
		want    []Object
	}{
		{name: "when ParseObjects with blobs left unread then returns the objects after them", printed: "blob b1 4\nx\ny\n\ncommit c100000000000000000000000000000000000000 1\nz\n", want: []Object{OtherObject{}, CommitObject{ID: "c100000000000000000000000000000000000000"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []Object{}
			for object, err := range ParseObjects(strings.NewReader(tt.printed)) {
				if err != nil {
					t.Fatal(err)
				}
				switch o := object.(type) {
				case Blob:
					got = append(got, OtherObject{})
				case CommitObject, OtherObject, NoObject:
					got = append(got, o)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
