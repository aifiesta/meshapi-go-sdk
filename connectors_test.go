package meshapi

import (
	"net/url"
	"testing"
)

func TestEndUserConnectionsPath(t *testing.T) {
	tests := []struct {
		name    string
		toolkit string
		want    string
	}{
		{"linear", "linear", "/v1/connectors/linear/end-users/connections"},
		{"jira", "jira", "/v1/connectors/jira/end-users/connections"},
		{"slash escaped", "a/b", "/v1/connectors/a%2Fb/end-users/connections"},
		{"space escaped", "a b", "/v1/connectors/a%20b/end-users/connections"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := endUserConnectionsPath(tt.toolkit); got != tt.want {
				t.Errorf("endUserConnectionsPath(%q) = %q, want %q", tt.toolkit, got, tt.want)
			}
		})
	}
}

func TestWithQuery(t *testing.T) {
	tests := []struct {
		name string
		path string
		qs   url.Values
		want string
	}{
		{"nil query", "/v1/x", nil, "/v1/x"},
		{"empty query", "/v1/x", url.Values{}, "/v1/x"},
		{"one value", "/v1/x", url.Values{"end_user_id": {"u_1"}}, "/v1/x?end_user_id=u_1"},
		{"escaped value", "/v1/x", url.Values{"k": {"a b"}}, "/v1/x?k=a+b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := withQuery(tt.path, tt.qs); got != tt.want {
				t.Errorf("withQuery() = %q, want %q", got, tt.want)
			}
		})
	}
}
