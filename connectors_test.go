package meshapi

import "testing"

func TestEndUserConnectionsPath(t *testing.T) {
	tests := []struct {
		name    string
		toolkit string
		want    string
	}{
		{"simple", "jira", "/v1/connectors/jira/end-users/connections"},
		{"slash escaped", "a/b", "/v1/connectors/a%2Fb/end-users/connections"},
		{"space escaped", "my kit", "/v1/connectors/my%20kit/end-users/connections"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := endUserConnectionsPath(tt.toolkit); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
