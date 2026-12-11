package meshapi

import "testing"

func TestEndUserConnectionsPath(t *testing.T) {
	tests := []struct {
		name    string
		toolkit string
		want    string
	}{
		{"linear", "linear", "/v1/connectors/linear/end-users/connections"},
		{"jira", "jira", "/v1/connectors/jira/end-users/connections"},
		{"escapes slash", "a/b", "/v1/connectors/a%2Fb/end-users/connections"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := endUserConnectionsPath(tt.toolkit); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEndUserConnectionsQuery(t *testing.T) {
	tests := []struct {
		name   string
		params EndUserConnectionParams
		want   string
	}{
		{"empty", EndUserConnectionParams{}, ""},
		{"end user", EndUserConnectionParams{EndUserID: "user 1"}, "end_user_id=user+1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := endUserConnectionsQuery(tt.params).Encode(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
