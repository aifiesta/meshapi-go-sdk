package meshapi

import (
	"errors"
	"fmt"
	"testing"
)

func TestRerankRemovedPath(t *testing.T) {
	if RerankRemovedPath != "/v1/rerank" {
		t.Fatalf("RerankRemovedPath = %q, want %q", RerankRemovedPath, "/v1/rerank")
	}
}

func TestErrRerankRemovedMessage(t *testing.T) {
	want := "meshapi: POST /v1/rerank has been removed from the API"
	if got := ErrRerankRemoved.Error(); got != want {
		t.Fatalf("ErrRerankRemoved.Error() = %q, want %q", got, want)
	}
}

func TestIsRerankRemoved(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil error", err: nil, want: false},
		{name: "sentinel", err: ErrRerankRemoved, want: true},
		{name: "wrapped once", err: fmt.Errorf("rerank call: %w", ErrRerankRemoved), want: true},
		{name: "wrapped twice", err: fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", ErrRerankRemoved)), want: true},
		{name: "unrelated error", err: errors.New("something else"), want: false},
		{name: "same text, different error", err: errors.New(ErrRerankRemoved.Error()), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRerankRemoved(tt.err); got != tt.want {
				t.Fatalf("IsRerankRemoved(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
