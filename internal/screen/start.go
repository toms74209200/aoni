package screen

import (
	"encoding/json"
	"os"
	"os/exec"

	"github.com/toms74209200/aoni/internal/change"
)

func Start(root string, command change.Command, commits change.Commits, comments []change.PacedComment) ([]byte, error) {
	arguments := []string{"-c", string(command) + ` "$@"`, "sh", string(commits.To), string(commits.From), "--background"}
	for _, comment := range comments {
		encoded, err := json.Marshal(struct {
			change.ScreenComment
			CreatedAt string `json:"createdAt"`
		}{ScreenComment: comment.ScreenComment, CreatedAt: comment.CreatedAt.UTC().Format("2006-01-02T15:04:05.000Z")})
		if err != nil {
			return nil, err
		}
		arguments = append(arguments, "--comment", string(encoded))
	}
	shell := exec.Command("sh", arguments...)
	shell.Dir = root
	shell.Stderr = os.Stderr
	return shell.Output()
}
