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
		{name: "unrelated error", err: errors.New("boom"), want: false},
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
		name string
		want string
	}{
		{name: "names method and path", want: "POST /v1/rerank"},
		{name: "says removed", want: "removed"},
		{name: "has sdk prefix", want: "meshapi:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(ErrRerankRemoved.Error(), tt.want) {
				t.Fatalf("ErrRerankRemoved = %q, want it to contain %q", ErrRerankRemoved.Error(), tt.want)
			}
		})
	}
}
