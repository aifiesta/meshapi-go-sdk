package meshapi

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrRerankRemoved(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "sentinel", err: ErrRerankRemoved, want: true},
		{name: "wrapped once", err: fmt.Errorf("rerank: %w", ErrRerankRemoved), want: true},
		{name: "wrapped twice", err: fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", ErrRerankRemoved)), want: true},
		{name: "unrelated error", err: errors.New("something else"), want: false},
		{name: "nil error", err: nil, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := errors.Is(tc.err, ErrRerankRemoved); got != tc.want {
				t.Fatalf("errors.Is(%v, ErrRerankRemoved) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestErrRerankRemovedMessage(t *testing.T) {
	if ErrRerankRemoved.Error() == "" {
		t.Fatal("ErrRerankRemoved must have a non-empty message")
	}
}
