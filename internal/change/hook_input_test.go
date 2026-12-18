//go:build small

package change

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"testing"
)

func TestReadHookInput(t *testing.T) {
	tests := []struct {
		name      string
		mode      fs.FileMode
		read      []byte
		readErr   error
		want      []byte
		wantErr   error
		wantReads int
	}{
		{name: "when ReadHookInput with a pipe then returns what it read", mode: fs.ModeNamedPipe, read: []byte(`{"transcript_path":"/t.jsonl"}`), want: []byte(`{"transcript_path":"/t.jsonl"}`), wantErr: nil, wantReads: 1},
		{name: "when ReadHookInput with a regular file then returns what it read", mode: 0, read: []byte("input"), want: []byte("input"), wantErr: nil, wantReads: 1},
		{name: "when ReadHookInput with a terminal then returns no input without reading", mode: fs.ModeDevice | fs.ModeCharDevice, read: []byte("typed"), want: nil, wantErr: nil, wantReads: 0},
		{name: "when ReadHookInput with a pipe that cannot be read then returns the error", mode: fs.ModeNamedPipe, readErr: errors.New("input/output error"), want: nil, wantErr: errors.New("input/output error"), wantReads: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reads int
			read := func() ([]byte, error) {
				reads++
				return tt.read, tt.readErr
			}

			got, err := ReadHookInput(tt.mode, read)

			if !reflect.DeepEqual(got, tt.want) || fmt.Sprint(err) != fmt.Sprint(tt.wantErr) || reads != tt.wantReads {
				t.Errorf("ReadHookInput() = %q, %v, read %d times, want %q, %v, read %d times", got, err, reads, tt.want, tt.wantErr, tt.wantReads)
			}
		})
	}
}

func TestParseStopInput(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		want  Transcript
	}{
		{name: "when ParseStopInput with the input of a Stop hook then returns the transcript it names", input: []byte(`{"session_id":"s","transcript_path":"/home/agent/t.jsonl","hook_event_name":"Stop","stop_hook_active":false}`), want: NamedTranscript{Path: "/home/agent/t.jsonl"}},
		{name: "when ParseStopInput with no input then returns no transcript", input: nil, want: NoTranscript{}},
		{name: "when ParseStopInput with input that is not JSON then returns no transcript", input: []byte("not JSON"), want: NoTranscript{}},
		{name: "when ParseStopInput with a JSON array then returns no transcript", input: []byte(`["/t.jsonl"]`), want: NoTranscript{}},
		{name: "when ParseStopInput with JSON null then returns no transcript", input: []byte(`null`), want: NoTranscript{}},
		{name: "when ParseStopInput with an object naming no transcript then returns no transcript", input: []byte(`{"hook_event_name":"Stop"}`), want: NoTranscript{}},
		{name: "when ParseStopInput with an empty transcript path then returns no transcript", input: []byte(`{"transcript_path":""}`), want: NoTranscript{}},
		{name: "when ParseStopInput with a transcript path that is not a string then returns no transcript", input: []byte(`{"transcript_path":1}`), want: NoTranscript{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseStopInput(tt.input)

			if got != tt.want {
				t.Errorf("ParseStopInput() = %v, want %v", got, tt.want)
			}
		})
	}
}
