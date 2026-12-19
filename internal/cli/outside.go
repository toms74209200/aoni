package cli

import (
	"io"

	"github.com/toms74209200/aoni/internal/change"
)

type outside struct {
	topLevel     func() (string, error)
	headTree     func() (string, error)
	subjects     func(change.Known) (string, error)
	readPolicies func(string) ([]change.PolicyFile, error)
	writeSetting func(string, change.Setting) change.SettingWriting
	keep         func(string, string, change.Keeping) error
	stdin        io.Reader
	stdout       io.Writer
	stderr       io.Writer
}
