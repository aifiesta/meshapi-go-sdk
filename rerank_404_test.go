package meshapi

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestRerankPath(t *testing.T) {
	if RerankPath != "/v1/rerank" {
		t.Fatalf("RerankPath = %q, want %q", RerankPath, "/v1/rerank")
	}
}

func TestErrRerankRemovedMessage(t *testing.T) {
	msg := ErrRerankRemoved.Error()
	for _, want := range []string{"POST", "/v1/rerank", "removed", "v1.0.508"} {
		if !strings.Contains(msg, want) {
			t.Errorf("ErrRerankRemoved message %q does not contain %q", msg, want)
		}
	}
}

func TestIsRerankRemoved(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "sentinel", err: ErrRerankRemoved, want: true},
		{name: "wrapped once", err: fmt.Errorf("call failed: %w", ErrRerankRemoved), want: true},
		{name: "wrapped twice", err: fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", ErrRerankRemoved)), want: true},
		{name: "unrelated error", err: errors.New("something else"), want: false},
		{name: "same text, different error", err: errors.New(ErrRerankRemoved.Error()), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRerankRemoved(tt.err); got != tt.want {
				t.Errorf("IsRerankRemoved(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
