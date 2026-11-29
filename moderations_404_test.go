package meshapi

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestIsModerationsNotFound(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil error", err: nil, want: false},
		{name: "plain error", err: errors.New("boom"), want: false},
		{name: "404 api error", err: &MeshAPIError{StatusCode: http.StatusNotFound}, want: true},
		{name: "wrapped 404 api error", err: fmt.Errorf("moderate: %w", &MeshAPIError{StatusCode: http.StatusNotFound}), want: true},
		{name: "400 api error", err: &MeshAPIError{StatusCode: http.StatusBadRequest}, want: false},
		{name: "500 api error", err: &MeshAPIError{StatusCode: http.StatusInternalServerError}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsModerationsNotFound(tt.err); got != tt.want {
				t.Errorf("IsModerationsNotFound() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestModerationsPath(t *testing.T) {
	if ModerationsPath != "/v1/moderations" {
		t.Errorf("ModerationsPath = %q, want %q", ModerationsPath, "/v1/moderations")
	}
}
