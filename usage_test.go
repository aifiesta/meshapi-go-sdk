package meshapi

import "testing"

func TestRequestPollsPath(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"request id", "req_123", "/v1/usage/requests/req_123/polls"},
		{"slash escaped", "req/1", "/v1/usage/requests/req%2F1/polls"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := requestPollsPath(tt.id); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
