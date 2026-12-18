package change

import (
	"encoding/json"
	"io/fs"
)

//sumtype:decl
type Transcript interface {
	transcript()
}

type NamedTranscript struct {
	Path string
}

type NoTranscript struct{}

func (NamedTranscript) transcript() {}
func (NoTranscript) transcript()    {}

func ReadHookInput(mode fs.FileMode, read func() ([]byte, error)) ([]byte, error) {
	if mode&fs.ModeCharDevice != 0 {
		return nil, nil
	}
	return read()
}

func ParseStopInput(input []byte) Transcript {
	var hook struct {
		TranscriptPath string `json:"transcript_path"`
	}
	if json.Unmarshal(input, &hook) != nil || hook.TranscriptPath == "" {
		return NoTranscript{}
	}
	return NamedTranscript{Path: hook.TranscriptPath}
}
