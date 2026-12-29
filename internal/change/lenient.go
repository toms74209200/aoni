package change

import "encoding/json"

type Lenient[T any] struct {
	Value T
}

func (l *Lenient[T]) UnmarshalJSON(content []byte) error {
	var value T
	if json.Unmarshal(content, &value) != nil {
		value = *new(T)
	}
	l.Value = value
	return nil
}
