package git

import (
	"os/exec"
	"sync"

	"github.com/toms74209200/aoni/internal/change"
)

func Places() (commonDir func() (string, error), topLevel func() (string, error)) {
	both := sync.OnceValues(func() (change.Places, error) {
		printed, err := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-common-dir", "--show-toplevel").Output()
		if err != nil {
			return change.Places{}, err
		}
		return change.ParsePlaces(string(printed))
	})
	return func() (string, error) {
			places, err := both()
			if err != nil {
				return CommonDir()
			}
			return places.CommonDir, nil
		}, func() (string, error) {
			places, err := both()
			if err != nil {
				return TopLevel()
			}
			return places.TopLevel, nil
		}
}
