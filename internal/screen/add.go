package screen

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Add(root string, command change.Command, port change.Port, comment change.ScreenComment) error {
	encoded, err := json.Marshal(comment)
	if err != nil {
		return err
	}
	shell := exec.Command("sh", "-c", string(command)+` "$@"`, "sh", "comment", "add", "--port", fmt.Sprintf("%d", port), string(encoded))
	shell.Dir = root
	shell.Stdout = os.Stderr
	shell.Stderr = os.Stderr
	return shell.Run()
}
