//go:build medium

package settings

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"testing/quick"

	"github.com/toms74209200/aoni/internal/change"
)

func TestWritePolicyProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when WritePolicy with no .shampoo then returns it written with the policy in its file", property: func(content []byte) bool {
			root := t.TempDir()

			got := WritePolicy(root, change.PolicyFile{Name: "tests", Content: content})

			written, err := os.ReadFile(filepath.Join(root, ".shampoo", "policies", "tests.toml"))
			return err == nil && reflect.DeepEqual(got, change.PolicyWritten{Path: ".shampoo/policies/tests.toml"}) && bytes.Equal(written, content)
		}},
		{name: "when WritePolicy with other policies then returns it written with the policy in its file beside them", property: func(content, other []byte) bool {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, ".shampoo", "policies"), os.ModePerm); err != nil {
				return false
			}
			if err := os.WriteFile(filepath.Join(root, ".shampoo", "policies", "errors.toml"), other, os.ModePerm); err != nil {
				return false
			}

			got := WritePolicy(root, change.PolicyFile{Name: "tests", Content: content})

			written, err := os.ReadFile(filepath.Join(root, ".shampoo", "policies", "tests.toml"))
			if err != nil {
				return false
			}
			beside, err := os.ReadFile(filepath.Join(root, ".shampoo", "policies", "errors.toml"))
			return err == nil && reflect.DeepEqual(got, change.PolicyWritten{Path: ".shampoo/policies/tests.toml"}) && bytes.Equal(written, content) && bytes.Equal(beside, other)
		}},
		{name: "when WritePolicy with the policy already there then returns it kept with the file as it was", property: func(content, existing []byte) bool {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, ".shampoo", "policies"), os.ModePerm); err != nil {
				return false
			}
			if err := os.WriteFile(filepath.Join(root, ".shampoo", "policies", "tests.toml"), existing, os.ModePerm); err != nil {
				return false
			}

			got := WritePolicy(root, change.PolicyFile{Name: "tests", Content: content})

			kept, err := os.ReadFile(filepath.Join(root, ".shampoo", "policies", "tests.toml"))
			return err == nil && reflect.DeepEqual(got, change.PolicyKept{Path: ".shampoo/policies/tests.toml"}) && bytes.Equal(kept, existing)
		}},
		{name: "when WritePolicy with a policy beyond the file size limit then returns it unwritten with no file left", property: func(first byte, rest []byte) bool {
			root := t.TempDir()
			var limit syscall.Rlimit
			if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
				return false
			}
			if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 1 << 20, Max: limit.Max}); err != nil {
				return false
			}

			got := WritePolicy(root, change.PolicyFile{Name: "tests", Content: append(bytes.Repeat([]byte{first}, 1<<20+1), rest...)})

			if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
				return false
			}
			unwritten, isUnwritten := got.(change.PolicyUnwritten)
			_, err := os.Stat(filepath.Join(root, ".shampoo", "policies", "tests.toml"))
			return isUnwritten && unwritten.Path == ".shampoo/policies/tests.toml" && errors.Is(unwritten.Err, syscall.EFBIG) && errors.Is(err, fs.ErrNotExist)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}
