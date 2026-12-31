package meshapi

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestErrRerankRemoved(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "sentinel", err: ErrRerankRemoved, want: true},
		{name: "wrapped", err: fmt.Errorf("call failed: %w", ErrRerankRemoved), want: true},
		{name: "other error", err: errors.New("boom"), want: false},
		{name: "nil", err: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, ErrRerankRemoved); got != tt.want {
				t.Errorf("errors.Is = %v, want %v", got, tt.want)
			}
		})
	}

	for _, name := range []string{"RerankResponse", "RerankResult", "RerankSpan", "RerankUsage"} {
		if !strings.Contains(ErrRerankRemoved.Error(), name) {
			t.Errorf("error message does not name %s", name)
		}
	}
}
