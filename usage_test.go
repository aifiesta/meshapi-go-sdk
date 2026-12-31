package meshapi

import "testing"

func TestRequestPollsPath(t *testing.T) {
	tests := []struct {
		name      string
		requestID string
		want      string
	}{
		{"plain id", "req_123", "/v1/usage/requests/req_123/polls"},
		{"slash escaped", "req/1", "/v1/usage/requests/req%2F1/polls"},
		{"hash escaped", "req#1", "/v1/usage/requests/req%231/polls"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := requestPollsPath(tc.requestID); got != tc.want {
				t.Fatalf("requestPollsPath(%q) = %q, want %q", tc.requestID, got, tc.want)
			}
		})
	}
}
