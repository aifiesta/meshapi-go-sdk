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
		{name: "other error", err: errors.New("boom"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRerankRemoved(tt.err); got != tt.want {
				t.Errorf("IsRerankRemoved(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestRerankPath(t *testing.T) {
	if RerankPath != "/v1/rerank" {
		t.Errorf("RerankPath = %q", RerankPath)
	}
}
