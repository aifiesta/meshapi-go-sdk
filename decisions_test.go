package meshapi

import (
	"encoding/json"
	"testing"
)

func TestDecisionsPath(t *testing.T) {
	if decisionsPath != "/v1/decisions" {
		t.Fatalf("decisionsPath = %q, want /v1/decisions", decisionsPath)
	}
}

func TestDecisionsRawResponse(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"object", `{"id":"d_1"}`},
		{"array", `[1,2]`},
		{"null", `null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out json.RawMessage
			if err := json.Unmarshal([]byte(tt.body), &out); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if string(out) != tt.body {
				t.Errorf("raw = %s, want %s", out, tt.body)
			}
		})
	}
}
