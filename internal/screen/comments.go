package screen

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Comments(root string, command change.Command, port change.Port) ([]byte, error) {
	shell := exec.Command("sh", "-c", string(command)+` "$@"`, "sh", "comment", "get", "--port", fmt.Sprintf("%d", port), "--format", "json")
	shell.Dir = root
	shell.Stderr = os.Stderr
	return shell.Output()
}
