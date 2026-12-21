package change

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type Waited time.Duration

type Waits struct {
	CI     *Waited `json:"ci-time,omitempty"`
	Review *Waited `json:"review-time,omitempty"`
}

func (w Waited) MarshalJSON() ([]byte, error) {
	return strconv.AppendInt(nil, int64(w/Waited(time.Minute)), 10), nil
}

func (w *Waited) UnmarshalJSON(content []byte) error {
	var minutes int64
	if err := json.Unmarshal(content, &minutes); err != nil {
		return fmt.Errorf("the wait is not a whole number of minutes: %w", err)
	}
	if minutes < 0 {
		return fmt.Errorf("the wait of %d minutes is negative", minutes)
	}
	*w = Waited(time.Duration(minutes) * time.Minute)
	return nil
}
