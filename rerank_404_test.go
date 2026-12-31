package meshapi

import (
	"errors"
	"testing"
)

func TestCheckEndpoint(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		wantErr error
	}{
		{name: "rerank removed", method: "POST", path: "/v1/rerank", wantErr: ErrRerankRemoved},
		{name: "lowercase method", method: "post", path: "/v1/rerank", wantErr: ErrRerankRemoved},
		{name: "trailing slash", method: "POST", path: "/v1/rerank/", wantErr: ErrRerankRemoved},
		{name: "query string", method: "POST", path: "/v1/rerank?x=1", wantErr: ErrRerankRemoved},
		{name: "rerank other method", method: "GET", path: "/v1/rerank", wantErr: nil},
		{name: "chat supported", method: "POST", path: "/v1/chat/completions", wantErr: nil},
		{name: "models supported", method: "GET", path: "/v1/models", wantErr: nil},
		{name: "root path", method: "GET", path: "/", wantErr: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckEndpoint(tt.method, tt.path)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CheckEndpoint(%q, %q) = %v, want %v", tt.method, tt.path, err, tt.wantErr)
			}
		})
	}
}

func TestRerankSpecVersion(t *testing.T) {
	if RerankSpecVersion != "v1.0.507" {
		t.Fatalf("RerankSpecVersion = %q, want v1.0.507", RerankSpecVersion)
	}
}
