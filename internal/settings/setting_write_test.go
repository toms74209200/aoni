//go:build medium

package settings

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"testing/quick"

	"github.com/toms74209200/aoni/internal/change"
)

func TestWriteSettingProperties(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when WriteSetting with no .shampoo then returns it written with the policy in its file", property: func(text string, review bool) bool {
			root := t.TempDir()
			policy := change.RecommendedPolicy{ID: "tests", Text: text, Review: review}

			got := WriteSetting(root, policy)

			written, err := os.ReadFile(filepath.Join(root, ".shampoo", "policies", "tests.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingWritten{Path: ".shampoo/policies/tests.toml"}) && bytes.Equal(written, policy.File().Content)
		}},
		{name: "when WriteSetting with other policies then returns it written with the policy in its file beside them", property: func(text string, review bool, other []byte) bool {
			root := t.TempDir()
			policy := change.RecommendedPolicy{ID: "tests", Text: text, Review: review}
			if err := os.MkdirAll(filepath.Join(root, ".shampoo", "policies"), os.ModePerm); err != nil {
				return false
			}
			if err := os.WriteFile(filepath.Join(root, ".shampoo", "policies", "errors.toml"), other, os.ModePerm); err != nil {
				return false
			}

			got := WriteSetting(root, policy)

			written, err := os.ReadFile(filepath.Join(root, ".shampoo", "policies", "tests.toml"))
			if err != nil {
				return false
			}
			beside, err := os.ReadFile(filepath.Join(root, ".shampoo", "policies", "errors.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingWritten{Path: ".shampoo/policies/tests.toml"}) && bytes.Equal(written, policy.File().Content) && bytes.Equal(beside, other)
		}},
		{name: "when WriteSetting with the policy already there then returns it kept with the file as it was", property: func(text string, review bool, existing []byte) bool {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, ".shampoo", "policies"), os.ModePerm); err != nil {
				return false
			}
			if err := os.WriteFile(filepath.Join(root, ".shampoo", "policies", "tests.toml"), existing, os.ModePerm); err != nil {
				return false
			}

			got := WriteSetting(root, change.RecommendedPolicy{ID: "tests", Text: text, Review: review})

			kept, err := os.ReadFile(filepath.Join(root, ".shampoo", "policies", "tests.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingKept{Path: ".shampoo/policies/tests.toml"}) && bytes.Equal(kept, existing)
		}},
		{name: "when WriteSetting with a rule then returns it written with the rule in its file under rules", property: func(content []byte) bool {
			root := t.TempDir()

			got := WriteSetting(root, change.RuleFile{Name: "lint", Content: content})

			written, err := os.ReadFile(filepath.Join(root, ".shampoo", "rules", "lint.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingWritten{Path: ".shampoo/rules/lint.toml"}) && bytes.Equal(written, content)
		}},
		{name: "when WriteSetting with a check then returns it written with the check in its file under checks", property: func(content []byte) bool {
			root := t.TempDir()

			got := WriteSetting(root, change.CheckFile{Name: "lint", Content: content})

			written, err := os.ReadFile(filepath.Join(root, ".shampoo", "checks", "lint.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingWritten{Path: ".shampoo/checks/lint.toml"}) && bytes.Equal(written, content)
		}},
		{name: "when WriteSetting with views then returns them written in the settings file of .shampoo", property: func(content []byte) bool {
			root := t.TempDir()

			got := WriteSetting(root, change.ViewsSettings{Content: content})

			written, err := os.ReadFile(filepath.Join(root, ".shampoo", "settings.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingWritten{Path: ".shampoo/settings.toml"}) && bytes.Equal(written, content)
		}},
		{name: "when WriteSetting with views and the settings file already there then returns it kept with the file as it was", property: func(content, existing []byte) bool {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, ".shampoo"), os.ModePerm); err != nil {
				return false
			}
			if err := os.WriteFile(filepath.Join(root, ".shampoo", "settings.toml"), existing, os.ModePerm); err != nil {
				return false
			}

			got := WriteSetting(root, change.ViewsSettings{Content: content})

			kept, err := os.ReadFile(filepath.Join(root, ".shampoo", "settings.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingKept{Path: ".shampoo/settings.toml"}) && bytes.Equal(kept, existing)
		}},
		{name: "when WriteSetting with the rule already there then returns it kept with the file as it was", property: func(content, existing []byte) bool {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, ".shampoo", "rules"), os.ModePerm); err != nil {
				return false
			}
			if err := os.WriteFile(filepath.Join(root, ".shampoo", "rules", "lint.toml"), existing, os.ModePerm); err != nil {
				return false
			}

			got := WriteSetting(root, change.RuleFile{Name: "lint", Content: content})

			kept, err := os.ReadFile(filepath.Join(root, ".shampoo", "rules", "lint.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingKept{Path: ".shampoo/rules/lint.toml"}) && bytes.Equal(kept, existing)
		}},
		{name: "when WriteSetting with the check already there then returns it kept with the file as it was", property: func(content, existing []byte) bool {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, ".shampoo", "checks"), os.ModePerm); err != nil {
				return false
			}
			if err := os.WriteFile(filepath.Join(root, ".shampoo", "checks", "lint.toml"), existing, os.ModePerm); err != nil {
				return false
			}

			got := WriteSetting(root, change.CheckFile{Name: "lint", Content: content})

			kept, err := os.ReadFile(filepath.Join(root, ".shampoo", "checks", "lint.toml"))
			return err == nil && reflect.DeepEqual(got, change.SettingKept{Path: ".shampoo/checks/lint.toml"}) && bytes.Equal(kept, existing)
		}},
		{name: "when WriteSetting with a policy beyond the file size limit then returns it unwritten with no file left", property: func(first byte, rest string) bool {
			root := t.TempDir()
			var limit syscall.Rlimit
			if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
				return false
			}
			if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 1 << 20, Max: limit.Max}); err != nil {
				return false
			}

			got := WriteSetting(root, change.RecommendedPolicy{ID: "tests", Text: strings.Repeat(string(rune(first)), 1<<20+1) + rest, Review: true})

			if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
				return false
			}
			unwritten, isUnwritten := got.(change.SettingUnwritten)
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
