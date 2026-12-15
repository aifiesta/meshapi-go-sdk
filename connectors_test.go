package meshapi

import "testing"

func TestEndUserConnectionsPath(t *testing.T) {
	tests := []struct {
		name    string
		toolkit string
		want    string
	}{
		{"simple", "linear", "/v1/connectors/linear/end-users/connections"},
		{"slash escaped", "a/b", "/v1/connectors/a%2Fb/end-users/connections"},
		{"space escaped", "my kit", "/v1/connectors/my%20kit/end-users/connections"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := endUserConnectionsPath(tc.toolkit); got != tc.want {
				t.Fatalf("endUserConnectionsPath(%q) = %q, want %q", tc.toolkit, got, tc.want)
			}
		})
	}
}
