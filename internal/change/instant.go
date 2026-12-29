package change

import "time"

type Instant int64

func (i Instant) MarshalText() ([]byte, error) {
	return []byte(time.UnixMilli(int64(i)).UTC().Format("2006-01-02T15:04:05.000Z")), nil
}
