package meshapi

import "testing"

func TestUsageRequestPollsPath(t *testing.T) {
	tests := []struct {
		name      string
		requestID string
		want      string
	}{
		{"plain id", "req_123", "/v1/usage/requests/req_123/polls"},
		{"escapes slash", "req/1", "/v1/usage/requests/req%2F1/polls"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := usageRequestPollsPath(tc.requestID); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
