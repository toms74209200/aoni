package change

import (
	"strings"
	"time"
)

//sumtype:decl
type TelemetryName interface {
	telemetryName()
}

type CloneName struct {
	Month string
}

type ArchiveName struct {
	Month string
}

type NoMonth struct{}

func (CloneName) telemetryName()   {}
func (ArchiveName) telemetryName() {}
func (NoMonth) telemetryName()     {}

func ParseTelemetryName(ref string) TelemetryName {
	month, name, _ := strings.Cut(strings.TrimPrefix(ref, "refs/aoni/telemetry/"), "/")
	if _, err := time.Parse("2006-01", month); err != nil || name == "" {
		return NoMonth{}
	}
	if strings.HasPrefix(name, "archive-") {
		return ArchiveName{Month: month}
	}
	return CloneName{Month: month}
}
