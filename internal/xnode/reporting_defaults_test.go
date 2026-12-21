package xnode

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLegacyTelemetryPolicyFieldsAreStripped(t *testing.T) {
	for _, raw := range []string{
		"",
		`{}`,
		`{"telemetry":{"report_seconds":12,"sample_seconds":3}}`,
		`{"telemetry":{"include_active_ips":true,"sample_seconds":12,"report_seconds":17}}`,
	} {
		config, err := DecodeGlobal(raw)
		if err != nil {
			t.Fatalf("DecodeGlobal(%s) failed: %v", raw, err)
		}
		canonical, err := json.Marshal(config)
		if err != nil || strings.Contains(string(canonical), "telemetry") || strings.Contains(string(canonical), "include_active_ips") {
			t.Fatalf("retired telemetry field escaped into output: %s %v", canonical, err)
		}
	}
}
