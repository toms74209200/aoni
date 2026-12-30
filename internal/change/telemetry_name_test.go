//go:build small

package change

import "testing"

func TestParseTelemetryName(t *testing.T) {
	tests := []struct {
		name string
		ref  string
		want TelemetryName
	}{
		{name: "when ParseTelemetryName with the ref of a clone then returns its month", ref: "refs/aoni/telemetry/2026-10/W", want: CloneName{Month: "2026-10"}},
		{name: "when ParseTelemetryName with the ref of an archive then returns its month", ref: "refs/aoni/telemetry/2026-10/archive-W", want: ArchiveName{Month: "2026-10"}},
		{name: "when ParseTelemetryName with a clone whose name begins like that of an archive then returns the clone", ref: "refs/aoni/telemetry/2026-10/archive", want: CloneName{Month: "2026-10"}},
		{name: "when ParseTelemetryName with a month no year has then returns no month", ref: "refs/aoni/telemetry/2026-00/W", want: NoMonth{}},
		{name: "when ParseTelemetryName with a month of one digit then returns no month", ref: "refs/aoni/telemetry/2026-1/W", want: NoMonth{}},
		{name: "when ParseTelemetryName with a month alone then returns no month", ref: "refs/aoni/telemetry/2026-10", want: NoMonth{}},
		{name: "when ParseTelemetryName with a ref that is no telemetry then returns no month", ref: "refs/aoni/remotes/origin/2026-10/W", want: NoMonth{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseTelemetryName(tt.ref); got != tt.want {
				t.Errorf("got %T %v, want %T %v", got, got, tt.want, tt.want)
			}
		})
	}
}
