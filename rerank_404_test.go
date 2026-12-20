package meshapi

import (
	"errors"
	"net/http"
	"testing"
)

func TestRerankStatusError(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		wantErr error
	}{
		{name: "not found maps to removed", status: http.StatusNotFound, wantErr: ErrRerankRemoved},
		{name: "ok is not an error", status: http.StatusOK, wantErr: nil},
		{name: "bad request is left to the caller", status: http.StatusBadRequest, wantErr: nil},
		{name: "server error is left to the caller", status: http.StatusInternalServerError, wantErr: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RerankStatusError(tt.status)
			if tt.wantErr == nil {
				if got != nil {
					t.Fatalf("RerankStatusError(%d) = %v, want nil", tt.status, got)
				}
				return
			}
			if !errors.Is(got, tt.wantErr) {
				t.Fatalf("RerankStatusError(%d) = %v, want %v", tt.status, got, tt.wantErr)
			}
		})
	}
}

func TestIsRerankPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: "/v1/rerank", want: true},
		{path: "/v1/chat/completions", want: false},
		{path: "/v1/models", want: false},
		{path: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := IsRerankPath(tt.path); got != tt.want {
				t.Fatalf("IsRerankPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestRerankRemovedInSpecVersion(t *testing.T) {
	if RerankRemovedInSpecVersion != "v1.0.496" {
		t.Fatalf("RerankRemovedInSpecVersion = %q, want v1.0.496", RerankRemovedInSpecVersion)
	}
}
