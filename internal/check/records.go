package check

import (
	"errors"
	"os"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func RunOnRecords(root string, command change.Command, records change.Records) (change.Exited, error) {
	file, err := os.CreateTemp("", "aoni-records-*.jsonl")
	if err != nil {
		return change.Exited{}, err
	}
	_, err = file.Write(records)
	err = errors.Join(err, file.Close())
	if err != nil {
		return change.Exited{}, errors.Join(err, os.Remove(file.Name()))
	}
	exited, err := Run(root, change.Command(strings.ReplaceAll(string(command), "<records>", "'"+strings.ReplaceAll(file.Name(), "'", `'\''`)+"'")))
	return exited, errors.Join(err, os.Remove(file.Name()))
}
