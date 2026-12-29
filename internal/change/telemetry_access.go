package change

import (
	"errors"
	"io/fs"
)

func ParseTelemetryRead[Database any](found error, open func() (Database, error), read func(Database) ([]byte, error)) LedgerRead {
	if errors.Is(found, fs.ErrNotExist) {
		return Absent{}
	}
	if found != nil {
		return Unreadable{Err: found}
	}
	database, err := open()
	if err != nil {
		return Unreadable{Err: err}
	}
	content, err := read(database)
	if err != nil {
		return Unreadable{Err: err}
	}
	return Present{Content: content}
}
