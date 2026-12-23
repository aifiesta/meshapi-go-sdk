package meshapi

import (
	"errors"
	"testing"
)

func TestRerankRemovedError(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		wantErr bool
	}{
		{name: "post rerank is removed", method: "POST", path: "/v1/rerank", wantErr: true},
		{name: "get rerank is not matched", method: "GET", path: "/v1/rerank", wantErr: false},
		{name: "chat completions unaffected", method: "POST", path: "/v1/chat/completions", wantErr: false},
		{name: "models unaffected", method: "GET", path: "/v1/models", wantErr: false},
		{name: "similar path unaffected", method: "POST", path: "/v1/rerank/extra", wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rerankRemovedError(tt.method, tt.path)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %s %s, got nil", tt.method, tt.path)
				}
				if !errors.Is(err, ErrRerankRemoved) {
					t.Fatalf("expected errors.Is(err, ErrRerankRemoved), got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error for %s %s, got %v", tt.method, tt.path, err)
			}
		})
	}
}

func TestRerankPath(t *testing.T) {
	if RerankPath != "/v1/rerank" {
		t.Fatalf("RerankPath = %q, want /v1/rerank", RerankPath)
	}
}
