package change

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Word string

func wordOf(target *Word) field {
	return func(path string, value json.RawMessage) error {
		var said string
		if err := json.Unmarshal(value, &said); err != nil {
			return fmt.Errorf("%s is of the wrong type: %w", path, err)
		}
		if strings.TrimSpace(said) == "" {
			return fmt.Errorf("%s is empty, null or only white space", path)
		}
		*target = Word(said)
		return nil
	}
}

func wordsOf(target *[]Word) field {
	return func(path string, value json.RawMessage) error {
		parsed, err := parseList(path, value, func(path string, item json.RawMessage) (Word, error) {
			var said Word
			err := wordOf(&said)(path, item)
			return said, err
		})
		if err != nil {
			return err
		}
		if len(parsed) == 0 {
			return fmt.Errorf("%s holds no item", path)
		}
		*target = parsed
		return nil
	}
}
