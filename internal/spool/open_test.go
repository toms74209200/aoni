//go:build medium

package spool_test

import (
	"io"
	"os"
	"testing"
	"testing/quick"

	"github.com/toms74209200/aoni/internal/spool"
)

func TestOpen(t *testing.T) {
	tests := []struct {
		name     string
		variable string
		left     []os.DirEntry
	}{
		{name: "when Open with something written then returns it from the start leaving no file", variable: "TMPDIR", left: []os.DirEntry{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(tt.variable, dir)
			property := func(first, second []byte) bool {
				file, err := spool.Open()
				if err != nil {
					t.Fatal(err)
				}
				left, err := os.ReadDir(dir)
				if err != nil || len(left) != len(tt.left) {
					t.Fatal(left, err)
				}
				for _, part := range [][]byte{first, second} {
					if _, err := file.Write(part); err != nil {
						t.Fatal(err)
					}
				}
				got, err := io.ReadAll(file)
				return err == nil && string(got) == string(first)+string(second) && file.Close() == nil
			}
			if err := quick.Check(property, nil); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestOpenWithNowhereToWrite(t *testing.T) {
	tests := []struct {
		name     string
		variable string
		dir      string
	}{
		{name: "when Open with no directory for temporary files then returns an error", variable: "TMPDIR", dir: "missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv(tt.variable, tt.dir)
			if file, err := spool.Open(); err == nil || file != nil {
				t.Errorf("got %v, %v, want an error alone", file, err)
			}
		})
	}
}
