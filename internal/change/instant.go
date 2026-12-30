package change

import (
	"fmt"
	"time"
)

type Instant int64

const instantLayout = "2006-01-02T15:04:05.000Z"

func ParseInstant(at time.Time) (Instant, error) {
	if year := at.UTC().Year(); year < 0 || year > 9999 {
		return 0, fmt.Errorf("no time of the year %d is recorded: a record writes a year in four digits", year)
	}
	return Instant(at.UnixMilli()), nil
}

func (i Instant) MarshalText() ([]byte, error) {
	return []byte(time.UnixMilli(int64(i)).UTC().Format(instantLayout)), nil
}

func (i *Instant) UnmarshalText(text []byte) error {
	at, err := time.Parse(time.RFC3339, string(text))
	if err != nil {
		return err
	}
	*i, err = ParseInstant(at)
	return err
}
