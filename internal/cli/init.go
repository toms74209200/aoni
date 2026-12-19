package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/toms74209200/aoni/internal/change"
)

func (o outside) init() (int, error) {
	root, err := o.topLevel()
	if err != nil {
		return 2, fmt.Errorf("cannot find the root of the repository to write .shampoo/ at: %w", err)
	}
	input, err := io.ReadAll(o.stdin)
	if err != nil {
		return 2, fmt.Errorf("cannot read the input of init: %w", err)
	}
	setup, err := change.ParseSetup(input)
	if err != nil {
		return 2, err
	}
	read, err := o.readPolicies(root)
	if err != nil {
		return 2, fmt.Errorf("cannot read the policies: %w", err)
	}
	found, err := change.ParsePolicies(read)
	if err != nil {
		return 2, err
	}
	files := setup.Settings()
	report := struct {
		Written []string `json:"written"`
		Kept    []string `json:"kept"`
	}{Written: []string{}, Kept: []string{}}
	written := change.Policies{}
	for _, file := range files {
		switch w := o.writeSetting(root, file).(type) {
		case change.SettingWritten:
			report.Written = append(report.Written, w.Path)
			if recommended, isPolicy := file.(change.RecommendedPolicy); isPolicy {
				written = append(written, recommended.Policy())
			}
		case change.SettingKept:
			report.Kept = append(report.Kept, w.Path)
		case change.SettingUnwritten:
			return 2, fmt.Errorf("cannot write %s: %w", w.Path, w.Err)
		}
	}
	if err := json.NewEncoder(o.stdout).Encode(report); err != nil {
		return 2, fmt.Errorf("cannot write the report of init: %w", err)
	}
	if _, err := fmt.Fprint(o.stderr, append(found, written...).ReviewNotice()); err != nil {
		return 2, fmt.Errorf("cannot write the notice of no policy marked for review: %w", err)
	}
	return 0, nil
}
