package meshapi

import "testing"

func TestIsMemoryWriteRetryable(t *testing.T) {
	tests := []struct {
		name   string
		status int
		code   string
		want   bool
	}{
		{"503 vector store unavailable", 503, "vector_store_unavailable", true},
		{"503 without code", 503, "", true},
		{"503 other code", 503, "provider_down", false},
		{"404 not found", 404, "not_found", false},
		{"500 with vector code", 500, "vector_store_unavailable", false},
		{"200 ok", 200, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsMemoryWriteRetryable(tt.status, tt.code); got != tt.want {
				t.Errorf("IsMemoryWriteRetryable(%d, %q) = %v, want %v", tt.status, tt.code, got, tt.want)
			}
		})
	}
}

func TestErrCodeVectorStoreUnavailable(t *testing.T) {
	if ErrCodeVectorStoreUnavailable != "vector_store_unavailable" {
		t.Fatalf("unexpected code %q", ErrCodeVectorStoreUnavailable)
	}
}
