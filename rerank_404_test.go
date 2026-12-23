package meshapi

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestRerankRemoved_Message(t *testing.T) {
	msg := ErrRerankRemoved.Error()
	for _, want := range []string{"POST", "/v1/rerank", "v1.0.510"} {
		if !strings.Contains(msg, want) {
			t.Errorf("ErrRerankRemoved message %q missing %q", msg, want)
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
		{name: "unrelated", err: errors.New("something else"), want: false},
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
