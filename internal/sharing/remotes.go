package sharing

import (
	"context"
	"strings"

	"github.com/toms74209200/aoni/internal/change"
)

func Remotes(ctx context.Context, heads change.RemoteHeads) ([]change.RemoteSharing, error) {
	printed, err := overNetwork(ctx, strings.NewReader(heads.SettingsFiles()), "cat-file", "--batch=%(objecttype) %(objectname) %(objectsize)").Output()
	if err != nil {
		return nil, err
	}
	return change.ParseRemoteSharings(heads, change.ParseObjects(strings.NewReader(printed)))
}
