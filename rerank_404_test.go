package meshapi

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsRerankRemoved(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "sentinel", err: ErrRerankRemoved, want: true},
		{name: "wrapped", err: fmt.Errorf("call: %w", ErrRerankRemoved), want: true},
		{name: "other", err: errors.New("boom"), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsRerankRemoved(tc.err); got != tc.want {
				t.Errorf("IsRerankRemoved(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
