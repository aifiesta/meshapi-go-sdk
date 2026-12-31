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
		{name: "unrelated error", err: errors.New("boom"), want: false},
		{name: "sentinel", err: ErrRerankRemoved, want: true},
		{name: "wrapped once", err: fmt.Errorf("rerank: %w", ErrRerankRemoved), want: true},
		{name: "wrapped twice", err: fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", ErrRerankRemoved)), want: true},
		{name: "same text, different error", err: errors.New(ErrRerankRemoved.Error()), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsRerankRemoved(tc.err); got != tc.want {
				t.Fatalf("IsRerankRemoved(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestErrRerankRemovedMessage(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "names the path", want: rerankPath},
		{name: "names RerankResponse", want: "RerankResponse"},
		{name: "names RerankResult", want: "RerankResult"},
		{name: "names RerankSpan", want: "RerankSpan"},
		{name: "names RerankUsage", want: "RerankUsage"},
	}

	msg := ErrRerankRemoved.Error()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(msg, tc.want) {
				t.Fatalf("ErrRerankRemoved message %q does not contain %q", msg, tc.want)
			}
		})
	}
}
