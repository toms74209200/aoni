package change

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"strings"
	"time"
)

//sumtype:decl
type Sharing interface {
	sharing()
}

type Unshared struct{}

type SharedSince Instant

type SharingUnread struct {
	Err error
}

type RemoteSharing struct {
	Remote  string
	Sharing Sharing
}

func (Unshared) sharing()      {}
func (SharedSince) sharing()   {}
func (SharingUnread) sharing() {}

func (r RemoteHeads) SettingsFiles() string {
	var files strings.Builder
	for _, head := range r {
		fmt.Fprintf(&files, "refs/remotes/%s/%s:.shampoo/settings.toml\n", head.Remote, head.Branch)
	}
	return files.String()
}

func ParseRemoteSharings(heads RemoteHeads, files iter.Seq2[Object, error]) ([]RemoteSharing, error) {
	sharings := make([]RemoteSharing, 0, len(heads))
	for file, err := range files {
		if err != nil {
			return nil, err
		}
		if len(sharings) == len(heads) {
			return nil, errors.New("git told more settings files than there are remotes")
		}
		remote := heads[len(sharings)].Remote
		switch f := file.(type) {
		case Blob:
			content, err := io.ReadAll(f.Content)
			if err != nil {
				return nil, err
			}
			sharings = append(sharings, RemoteSharing{Remote: remote, Sharing: ParseSharing(content)})
		case NoObject:
			sharings = append(sharings, RemoteSharing{Remote: remote, Sharing: Unshared{}})
		case CommitObject, OtherObject:
			sharings = append(sharings, RemoteSharing{Remote: remote, Sharing: SharingUnread{Err: errors.New("cannot read share-since: .shampoo/settings.toml is no file")}})
		}
	}
	if len(sharings) < len(heads) {
		return nil, errors.New("git told fewer settings files than there are remotes")
	}
	return sharings, nil
}

func ParseSharing(settingsFile []byte) Sharing {
	var table struct {
		ShareSince any `toml:"share-since"`
	}
	if err := ParseSettingsFile(settingsFile).decode("telemetry", &table); err != nil {
		return SharingUnread{Err: fmt.Errorf("cannot read share-since: %w", err)}
	}
	switch since := table.ShareSince.(type) {
	case nil:
		return Unshared{}
	case time.Time:
		if since.Location().String() == "date-local" {
			return SharedSince(time.Date(since.Year(), since.Month(), since.Day(), 0, 0, 0, 0, time.UTC).UnixMilli())
		}
	}
	return SharingUnread{Err: fmt.Errorf("share-since is a day such as 2026-12-29 without quotes, not %v", table.ShareSince)}
}
