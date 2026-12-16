package screen

import (
	"os"
	"syscall"

	"github.com/toms74209200/aoni/internal/change"
)

func Stop(pid change.Pid) error {
	process, err := os.FindProcess(int(pid))
	if err != nil {
		return err
	}
	return process.Signal(syscall.SIGTERM)
}
