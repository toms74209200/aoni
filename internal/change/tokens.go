package change

import (
	"encoding/json"
	"fmt"
)

type Tokens struct {
	Input         Tally `json:"input"`
	CacheCreation Tally `json:"cache-creation"`
	CacheRead     Tally `json:"cache-read"`
	Output        Tally `json:"output"`
}

func ParseSpent(records [][]byte) (*Tokens, error) {
	if len(records) == 0 {
		return nil, nil
	}
	var total Tokens
	for _, record := range records {
		var tokens Tokens
		if err := json.Unmarshal(record, &tokens); err != nil {
			return nil, fmt.Errorf("the ledger is broken: the tokens of a stop %s: %w", record, err)
		}
		total.Input += tokens.Input
		total.CacheCreation += tokens.CacheCreation
		total.CacheRead += tokens.CacheRead
		total.Output += tokens.Output
	}
	return &total, nil
}
