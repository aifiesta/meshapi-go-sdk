package meshapi

import (
	"encoding/json"
	"testing"
)

func TestDecisionsPath(t *testing.T) {
	if decisionsPath != "/v1/decisions" {
		t.Fatalf("got %q", decisionsPath)
	}
}

func TestDecisionsRawResponseDecode(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"object", `{"id":"x"}`},
		{"empty object", `{}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var raw json.RawMessage
			if err := json.Unmarshal([]byte(tc.body), &raw); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if string(raw) != tc.body {
				t.Fatalf("got %s, want %s", raw, tc.body)
			}
		})
	}
}
