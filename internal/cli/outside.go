package cli

import (
	"io"

	"github.com/toms74209200/aoni/internal/change"
)

type outside struct {
	topLevel     func() (string, error)
	readPolicies func(string) ([]change.PolicyFile, error)
	writeSetting func(string, change.Setting) change.SettingWriting
	stdin        io.Reader
	stdout       io.Writer
	stderr       io.Writer
}
