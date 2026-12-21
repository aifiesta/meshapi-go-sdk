package meshapi

import (
	"errors"
	"testing"
)

func TestIsRerankOperation(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   bool
	}{
		{name: "post rerank", method: "POST", path: "/v1/rerank", want: true},
		{name: "lowercase method", method: "post", path: "/v1/rerank", want: true},
		{name: "trailing slash", method: "POST", path: "/v1/rerank/", want: true},
		{name: "query string", method: "POST", path: "/v1/rerank?x=1", want: true},
		{name: "get rerank", method: "GET", path: "/v1/rerank", want: false},
		{name: "chat completions", method: "POST", path: "/v1/chat/completions", want: false},
		{name: "models", method: "GET", path: "/v1/models", want: false},
		{name: "rerank prefix only", method: "POST", path: "/v1/reranker", want: false},
		{name: "empty", method: "", path: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRerankOperation(tt.method, tt.path); got != tt.want {
				t.Fatalf("IsRerankOperation(%q, %q) = %v, want %v", tt.method, tt.path, got, tt.want)
			}
		})
	}
}

func TestCheckRerankOperation(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		wantErr error
	}{
		{name: "rerank refused", method: "POST", path: "/v1/rerank", wantErr: ErrRerankUnavailable},
		{name: "chat allowed", method: "POST", path: "/v1/chat/completions", wantErr: nil},
		{name: "models allowed", method: "GET", path: "/v1/models", wantErr: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckRerankOperation(tt.method, tt.path)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CheckRerankOperation(%q, %q) = %v, want %v", tt.method, tt.path, err, tt.wantErr)
			}
		})
	}
}
