package change

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
)

type Tokens struct {
	Input         Tally `json:"input"`
	CacheCreation Tally `json:"cache-creation"`
	CacheRead     Tally `json:"cache-read"`
	Output        Tally `json:"output"`
}

type Offset int

type Offsets map[string]Offset

type Transcripts map[string][]byte

func (o *Offset) UnmarshalJSON(content []byte) error {
	var at int
	if err := json.Unmarshal(content, &at); err != nil {
		return fmt.Errorf("the offset is not a whole number: %w", err)
	}
	if at < 0 {
		return fmt.Errorf("the offset %d is negative", at)
	}
	*o = Offset(at)
	return nil
}

func ParseOffsets(read LedgerRead) (Offsets, error) {
	switch r := read.(type) {
	case Absent:
		return Offsets{}, nil
	case Present:
		var offsets Offsets
		if err := json.Unmarshal(r.Content, &offsets); err != nil {
			return nil, fmt.Errorf("the offsets of the transcripts are broken: %w", err)
		}
		return offsets, nil
	case Unreadable:
		return nil, fmt.Errorf("cannot read the offsets of the transcripts: %w", r.Err)
	}
	return nil, fmt.Errorf("the offsets of the transcripts were not read: %v", read)
}

func (o Offsets) Read(transcripts Transcripts) (Tokens, Offsets) {
	var tokens Tokens
	moved := Offsets{}
	maps.Copy(moved, o)
	for path, transcript := range transcripts {
		end := bytes.LastIndexByte(transcript, '\n') + 1
		from := int(o[path])
		if from > end {
			from = 0
		}
		messages := map[string]Tokens{}
		for _, line := range bytes.Split(transcript[from:end], []byte("\n")) {
			var entry struct {
				Message struct {
					ID    string `json:"id"`
					Usage *struct {
						Input         Tally `json:"input_tokens"`
						CacheCreation Tally `json:"cache_creation_input_tokens"`
						CacheRead     Tally `json:"cache_read_input_tokens"`
						Output        Tally `json:"output_tokens"`
					} `json:"usage"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &entry) != nil || entry.Message.ID == "" || entry.Message.Usage == nil {
				continue
			}
			messages[entry.Message.ID] = Tokens{
				Input:         entry.Message.Usage.Input,
				CacheCreation: entry.Message.Usage.CacheCreation,
				CacheRead:     entry.Message.Usage.CacheRead,
				Output:        entry.Message.Usage.Output,
			}
		}
		for _, message := range messages {
			tokens.Input += message.Input
			tokens.CacheCreation += message.CacheCreation
			tokens.CacheRead += message.CacheRead
			tokens.Output += message.Output
		}
		moved[path] = Offset(end)
	}
	return tokens, moved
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
