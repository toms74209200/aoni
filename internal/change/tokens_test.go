//go:build small

package change

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"testing/quick"
)

func TestParseOffsets(t *testing.T) {
	tests := []struct {
		name    string
		read    LedgerRead
		want    Offsets
		wantErr string
	}{
		{name: "when ParseOffsets with no offsets kept then returns none", read: Absent{}, want: Offsets{}, wantErr: `<nil>`},
		{name: "when ParseOffsets with offsets that were not read then returns an error", read: nil, want: nil, wantErr: `the offsets of the transcripts were not read: <nil>`},
		{name: "when ParseOffsets with the offsets of two transcripts then returns them", read: Present{Content: []byte(`{"/a.jsonl":10,"/b.jsonl":0}`)}, want: Offsets{"/a.jsonl": 10, "/b.jsonl": 0}, wantErr: `<nil>`},
		{name: "when ParseOffsets with a negative offset then returns an error", read: Present{Content: []byte(`{"/a.jsonl":-1}`)}, want: nil, wantErr: `the offsets of the transcripts are broken: the offset -1 is negative`},
		{name: "when ParseOffsets with an offset that is not a whole number then returns an error", read: Present{Content: []byte(`{"/a.jsonl":1.5}`)}, want: nil, wantErr: `the offsets of the transcripts are broken: the offset is not a whole number: json: cannot unmarshal number 1.5 into Go value of type int`},
		{name: "when ParseOffsets with offsets that are not an object then returns an error", read: Present{Content: []byte(`[1]`)}, want: nil, wantErr: `the offsets of the transcripts are broken: json: cannot unmarshal array into Go value of type change.Offsets`},
		{name: "when ParseOffsets with offsets that cannot be read then returns an error", read: Unreadable{Err: errors.New("permission denied")}, want: nil, wantErr: `cannot read the offsets of the transcripts: permission denied`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseOffsets(tt.read)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("ParseOffsets() = %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestOffsetsRead(t *testing.T) {
	tests := []struct {
		name        string
		offsets     Offsets
		transcripts Transcripts
		want        Tokens
		wantMoved   Offsets
	}{
		{name: "when Read with a transcript never read then returns the tokens of every message by kind and its end", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("{\"type\":\"user\"}\n{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"id\":\"msg_2\",\"usage\":{\"input_tokens\":10,\"cache_creation_input_tokens\":20,\"cache_read_input_tokens\":30,\"output_tokens\":40}}}\n")}, want: Tokens{Input: 11, CacheCreation: 22, CacheRead: 33, Output: 44}, wantMoved: Offsets{"/t.jsonl": 284}},
		{name: "when Read with a transcript read up to its first line then returns the tokens after it", offsets: Offsets{"/t.jsonl": 132}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"id\":\"msg_2\",\"usage\":{\"input_tokens\":10,\"cache_creation_input_tokens\":20,\"cache_read_input_tokens\":30,\"output_tokens\":40}}}\n")}, want: Tokens{Input: 10, CacheCreation: 20, CacheRead: 30, Output: 40}, wantMoved: Offsets{"/t.jsonl": 268}},
		{name: "when Read with a last line still being written then returns the tokens before it and the end of the last ended line", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"id\":\"msg_2\",\"usage\":{\"input_tokens\":10,")}, want: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, wantMoved: Offsets{"/t.jsonl": 132}},
		{name: "when Read with a transcript shorter than its offset then returns the tokens from its start", offsets: Offsets{"/t.jsonl": 1000}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, want: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, wantMoved: Offsets{"/t.jsonl": 132}},
		{name: "when Read with an empty transcript then returns no tokens and the offset 0", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("")}, want: Tokens{}, wantMoved: Offsets{"/t.jsonl": 0}},
		{name: "when Read with lines that are not JSON or whose usage is broken then returns the tokens of the other lines", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("not JSON\n{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":-1,\"output_tokens\":100}}}\n{\"message\":\"text\"}\n{\"message\":{\"id\":\"msg_2\",\"usage\":{\"output_tokens\":4}}}\n")}, want: Tokens{Output: 4}, wantMoved: Offsets{"/t.jsonl": 158}},
		{name: "when Read with a message written on two lines then returns its tokens once", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, want: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, wantMoved: Offsets{"/t.jsonl": 264}},
		{name: "when Read with a message written on two lines with different usages then returns the usage of the last line", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":40}}}\n{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, want: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, wantMoved: Offsets{"/t.jsonl": 265}},
		{name: "when Read with a message whose last line has no usage then returns the usage of its line with one", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"id\":\"msg_1\",\"content\":\"text\"}}\n")}, want: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, wantMoved: Offsets{"/t.jsonl": 176}},
		{name: "when Read with lines with a usage and no id then returns the tokens of the other lines", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"usage\":{\"input_tokens\":10,\"cache_creation_input_tokens\":20,\"cache_read_input_tokens\":30,\"output_tokens\":40}}}\n{\"message\":{\"usage\":{\"input_tokens\":10,\"cache_creation_input_tokens\":20,\"cache_read_input_tokens\":30,\"output_tokens\":40}}}\n")}, want: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, wantMoved: Offsets{"/t.jsonl": 378}},
		{name: "when Read with a message read by an earlier read written again then returns its tokens again", offsets: Offsets{"/t.jsonl": 132}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, want: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, wantMoved: Offsets{"/t.jsonl": 264}},
		{name: "when Read with the offsets of other transcripts then returns them kept", offsets: Offsets{"/other.jsonl": 7}, transcripts: Transcripts{"/t.jsonl": []byte("{}\n")}, want: Tokens{}, wantMoved: Offsets{"/other.jsonl": 7, "/t.jsonl": 3}},
		{name: "when Read with a transcript and a subagent transcript then returns the tokens of both and the end of each", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n"), "/t/subagents/agent-1.jsonl": []byte("{\"message\":{\"id\":\"msg_2\",\"usage\":{\"input_tokens\":10,\"cache_creation_input_tokens\":20,\"cache_read_input_tokens\":30,\"output_tokens\":40}}}\n")}, want: Tokens{Input: 11, CacheCreation: 22, CacheRead: 33, Output: 44}, wantMoved: Offsets{"/t.jsonl": 132, "/t/subagents/agent-1.jsonl": 136}},
		{name: "when Read with a message in a transcript and in a subagent transcript then returns its tokens for each", offsets: Offsets{}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n"), "/t/subagents/agent-1.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, want: Tokens{Input: 2, CacheCreation: 4, CacheRead: 6, Output: 8}, wantMoved: Offsets{"/t.jsonl": 132, "/t/subagents/agent-1.jsonl": 132}},
		{name: "when Read with transcripts read up to different offsets then returns the tokens after the offset of each", offsets: Offsets{"/t.jsonl": 132, "/t/subagents/agent-1.jsonl": 0}, transcripts: Transcripts{"/t.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n{\"message\":{\"id\":\"msg_2\",\"usage\":{\"input_tokens\":10,\"cache_creation_input_tokens\":20,\"cache_read_input_tokens\":30,\"output_tokens\":40}}}\n"), "/t/subagents/agent-1.jsonl": []byte("{\"message\":{\"id\":\"msg_1\",\"usage\":{\"input_tokens\":1,\"cache_creation_input_tokens\":2,\"cache_read_input_tokens\":3,\"output_tokens\":4}}}\n")}, want: Tokens{Input: 11, CacheCreation: 22, CacheRead: 33, Output: 44}, wantMoved: Offsets{"/t.jsonl": 268, "/t/subagents/agent-1.jsonl": 132}},
		{name: "when Read with no offsets then returns the offset of the transcript", offsets: nil, transcripts: Transcripts{"/t.jsonl": []byte("{}\n")}, want: Tokens{}, wantMoved: Offsets{"/t.jsonl": 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, moved := tt.offsets.Read(NamedTranscript{}, tt.transcripts)

			if got != tt.want || !reflect.DeepEqual(moved, tt.wantMoved) {
				t.Errorf("Read() = %v, %v, want %v, %v", got, moved, tt.want, tt.wantMoved)
			}
		})
	}
}

func TestOffsetsReadUses(t *testing.T) {
	tests := []struct {
		name        string
		session     NamedTranscript
		transcripts Transcripts
		want        []Use
	}{
		{name: "when Read with a message that tells its time, its model and its parts then returns its use with them", session: NamedTranscript{Path: "/t.jsonl"}, transcripts: Transcripts{"/t.jsonl": []byte(`{"timestamp":"2026-12-29T01:02:03.456Z","message":{"id":"msg_1","model":"claude-opus-4-5","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":2},"output_tokens_details":{"thinking_tokens":3}}}}
`)}, want: []Use{{At: new(Instant(1798506123456)), Model: NamedModel{Name: "claude-opus-4-5"}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Parts: Parts{CacheCreation5m: new(Tally(0)), CacheCreation1h: new(Tally(2)), Thinking: new(Tally(3))}}}},
		{name: "when Read with a message that tells its tokens alone then returns its use without the rest", session: NamedTranscript{Path: "/t.jsonl"}, transcripts: Transcripts{"/t.jsonl": []byte(`{"message":{"id":"msg_1","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4}}}
`)}, want: []Use{{Model: UnnamedModel{}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}}},
		{name: "when Read with a time, a model and parts of other types than expected then returns the use without them", session: NamedTranscript{Path: "/t.jsonl"}, transcripts: Transcripts{"/t.jsonl": []byte(`{"timestamp":1798506123456,"message":{"id":"msg_1","model":5,"usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4,"cache_creation":{"ephemeral_5m_input_tokens":"2","ephemeral_1h_input_tokens":1.5},"output_tokens_details":[3]}}}
`)}, want: []Use{{Model: UnnamedModel{}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}}},
		{name: "when Read with one part of another type than expected then returns the use with the other parts", session: NamedTranscript{Path: "/t.jsonl"}, transcripts: Transcripts{"/t.jsonl": []byte(`{"timestamp":"yesterday","message":{"id":"msg_1","model":"","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4,"cache_creation":{"ephemeral_5m_input_tokens":-1,"ephemeral_1h_input_tokens":2},"output_tokens_details":null}}}
`)}, want: []Use{{Model: UnnamedModel{}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}, Parts: Parts{CacheCreation1h: new(Tally(2))}}}},
		{name: "when Read with a message written on two lines around another one then returns one use of its last line before that of the other", session: NamedTranscript{Path: "/t.jsonl"}, transcripts: Transcripts{"/t.jsonl": []byte(`{"timestamp":"2026-12-29T01:02:03.456Z","message":{"id":"msg_1","model":"a","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4}}}
{"message":{"id":"msg_2","model":"b","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4}}}
{"timestamp":"2026-12-29T01:02:04+00:00","message":{"id":"msg_1","model":"c","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4}}}
`)}, want: []Use{{At: new(Instant(1798506124000)), Model: NamedModel{Name: "c"}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}, {Model: NamedModel{Name: "b"}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}}},
		{name: "when Read with a message whose last line used no tokens then returns no use", session: NamedTranscript{Path: "/t.jsonl"}, transcripts: Transcripts{"/t.jsonl": []byte(`{"message":{"id":"msg_1","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4}}}
{"message":{"id":"msg_1","model":"<synthetic>","usage":{"input_tokens":0,"output_tokens":0}}}
`)}, want: nil},
		{name: "when Read with a transcript of the session and one of a subagent then returns the uses of the agent before those of the subagent", session: NamedTranscript{Path: "/t.jsonl"}, transcripts: Transcripts{"/t/subagents/agent-1.jsonl": []byte(`{"message":{"id":"msg_1","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4}}}
`), "/t.jsonl": []byte(`{"message":{"id":"msg_1","usage":{"input_tokens":1,"cache_creation_input_tokens":2,"cache_read_input_tokens":3,"output_tokens":4}}}
`)}, want: []Use{{Model: UnnamedModel{}, UsedBy: "agent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}, {Model: UnnamedModel{}, UsedBy: "subagent", Tokens: Tokens{Input: 1, CacheCreation: 2, CacheRead: 3, Output: 4}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, got, _ := Offsets{}.Read(tt.session, tt.transcripts)

			var sum Tokens
			for _, use := range got {
				sum.Input += use.Tokens.Input
				sum.CacheCreation += use.Tokens.CacheCreation
				sum.CacheRead += use.Tokens.CacheRead
				sum.Output += use.Tokens.Output
			}
			if !reflect.DeepEqual(got, tt.want) || sum != tokens {
				t.Errorf("Read() = %+v adding up to %v, want %+v adding up to %v", got, sum, tt.want, tokens)
			}
		})
	}
}

func TestOffsetsReadProperty(t *testing.T) {
	tests := []struct {
		name     string
		property any
	}{
		{name: "when Read with the offset of any other transcript then returns it kept", property: func(path string, other string, at uint16, transcript []byte) bool {
			_, _, moved := Offsets{other: Offset(at)}.Read(NamedTranscript{Path: path}, Transcripts{path: transcript})
			return path == other || moved[other] == Offset(at)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := quick.Check(tt.property, nil)

			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseSpent(t *testing.T) {
	tests := []struct {
		name    string
		records [][]byte
		want    *Tokens
		wantErr string
	}{
		{name: "when ParseSpent with no tokens recorded then returns none", records: nil, want: nil, wantErr: `<nil>`},
		{name: "when ParseSpent with the tokens of two stops then returns their sum by kind", records: [][]byte{[]byte(`{"input":1,"cache-creation":2,"cache-read":3,"output":4}`), []byte(`{"input":10,"cache-creation":20,"cache-read":30,"output":40}`)}, want: &Tokens{Input: 11, CacheCreation: 22, CacheRead: 33, Output: 44}, wantErr: `<nil>`},
		{name: "when ParseSpent with the tokens of a stop that read none then returns 0 of each kind", records: [][]byte{[]byte(`{"input":0,"cache-creation":0,"cache-read":0,"output":0}`)}, want: &Tokens{}, wantErr: `<nil>`},
		{name: "when ParseSpent with negative tokens then returns an error naming the record", records: [][]byte{[]byte(`{"input":-1}`)}, want: nil, wantErr: `the ledger is broken: the tokens of a stop {"input":-1}: the tally -1 is negative`},
		{name: "when ParseSpent with tokens that are not JSON then returns an error naming the record", records: [][]byte{[]byte(`{`)}, want: nil, wantErr: `the ledger is broken: the tokens of a stop {: unexpected end of JSON input`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSpent(tt.records)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != tt.wantErr {
				t.Errorf("ParseSpent() = %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
