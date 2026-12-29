package change

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"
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

func (o Offsets) Read(session NamedTranscript, transcripts Transcripts) (Tokens, []Use, Offsets) {
	var tokens Tokens
	var uses []Use
	moved := Offsets{}
	maps.Copy(moved, o)
	for _, path := range slices.Sorted(maps.Keys(transcripts)) {
		transcript := transcripts[path]
		end := bytes.LastIndexByte(transcript, '\n') + 1
		from := int(o[path])
		if from > end {
			from = 0
		}
		usedBy := UsedBySubagent
		if path == session.Path {
			usedBy = UsedByAgent
		}
		places := map[string]int{}
		messages := []Use{}
		for _, line := range bytes.Split(transcript[from:end], []byte("\n")) {
			var entry struct {
				Timestamp Lenient[*time.Time] `json:"timestamp"`
				Message   struct {
					ID    string          `json:"id"`
					Model Lenient[string] `json:"model"`
					Usage *struct {
						Input                Tally `json:"input_tokens"`
						CacheCreation        Tally `json:"cache_creation_input_tokens"`
						CacheRead            Tally `json:"cache_read_input_tokens"`
						Output               Tally `json:"output_tokens"`
						CacheCreationDetails Lenient[struct {
							Kept5m Lenient[*Tally] `json:"ephemeral_5m_input_tokens"`
							Kept1h Lenient[*Tally] `json:"ephemeral_1h_input_tokens"`
						}] `json:"cache_creation"`
						OutputDetails Lenient[struct {
							Thinking Lenient[*Tally] `json:"thinking_tokens"`
						}] `json:"output_tokens_details"`
					} `json:"usage"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &entry) != nil || entry.Message.ID == "" || entry.Message.Usage == nil {
				continue
			}
			usage := entry.Message.Usage
			use := Use{
				Model:  UnnamedModel{},
				UsedBy: usedBy,
				Tokens: Tokens{Input: usage.Input, CacheCreation: usage.CacheCreation, CacheRead: usage.CacheRead, Output: usage.Output},
				Parts:  Parts{CacheCreation5m: usage.CacheCreationDetails.Value.Kept5m.Value, CacheCreation1h: usage.CacheCreationDetails.Value.Kept1h.Value, Thinking: usage.OutputDetails.Value.Thinking.Value},
			}
			if entry.Timestamp.Value != nil {
				use.At = new(Instant(entry.Timestamp.Value.UnixMilli()))
			}
			if entry.Message.Model.Value != "" {
				use.Model = NamedModel{Name: entry.Message.Model.Value}
			}
			place, again := places[entry.Message.ID]
			if again {
				messages[place] = use
				continue
			}
			places[entry.Message.ID] = len(messages)
			messages = append(messages, use)
		}
		for _, use := range messages {
			if use.Tokens == (Tokens{}) {
				continue
			}
			uses = append(uses, use)
			tokens.Input += use.Tokens.Input
			tokens.CacheCreation += use.Tokens.CacheCreation
			tokens.CacheRead += use.Tokens.CacheRead
			tokens.Output += use.Tokens.Output
		}
		moved[path] = Offset(end)
	}
	return tokens, uses, moved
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
