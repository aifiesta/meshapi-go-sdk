package meshapi

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestIsRerankRemoved(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil error", err: nil, want: false},
		{name: "sentinel", err: ErrRerankRemoved, want: true},
		{name: "wrapped once", err: fmt.Errorf("rerank: %w", ErrRerankRemoved), want: true},
		{name: "wrapped twice", err: fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", ErrRerankRemoved)), want: true},
		{name: "unrelated error", err: errors.New("something else"), want: false},
		{name: "same text different error", err: errors.New(ErrRerankRemoved.Error()), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRerankRemoved(tt.err); got != tt.want {
				t.Fatalf("IsRerankRemoved(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestErrRerankRemovedMessage(t *testing.T) {
	tests := []struct {
		name   string
		substr string
	}{
		{name: "names RerankResponse", substr: "RerankResponse"},
		{name: "names RerankResult", substr: "RerankResult"},
		{name: "names RerankSpan", substr: "RerankSpan"},
		{name: "names RerankUsage", substr: "RerankUsage"},
		{name: "names spec version", substr: "v1.0.492"},
	}

	msg := ErrRerankRemoved.Error()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(msg, tt.substr) {
				t.Fatalf("ErrRerankRemoved message %q does not contain %q", msg, tt.substr)
			}
		})
	}
}
