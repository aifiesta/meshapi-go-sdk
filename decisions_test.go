package meshapi

import (
	"encoding/json"
	"testing"
)

func TestDecisionsPath(t *testing.T) {
	if decisionsPath != "/v1/decisions" {
		t.Fatalf("decisionsPath = %q", decisionsPath)
	}
}

func TestDecisionRequestEncode(t *testing.T) {
	tests := []struct {
		name string
		req  DecisionRequest
		want string
	}{
		{"model only", DecisionRequest{Model: "m"}, `{"model":"m"}`},
		{"with state", DecisionRequest{Model: "m", State: "s"}, `{"model":"m","state":"s"}`},
		{
			"with questions",
			DecisionRequest{Model: "m", Questions: []map[string]string{{"name": "q1"}}},
			`{"model":"m","questions":[{"name":"q1"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.req)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(b) != tt.want {
				t.Fatalf("got %s, want %s", b, tt.want)
			}
		})
	}
}
