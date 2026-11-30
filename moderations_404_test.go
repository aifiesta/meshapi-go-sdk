package meshapi

import (
	"errors"
	"fmt"
	"testing"
)

func TestModerationsNotFoundStatus(t *testing.T) {
	if ModerationsNotFoundStatus != 404 {
		t.Fatalf("ModerationsNotFoundStatus = %d, want 404", ModerationsNotFoundStatus)
	}
}

func TestIsModerationsNotFound_NonAPIErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "nil", err: nil},
		{name: "plain error", err: errors.New("boom")},
		{name: "wrapped plain error", err: fmt.Errorf("call: %w", errors.New("boom"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if IsModerationsNotFound(tt.err) {
				t.Fatalf("IsModerationsNotFound(%v) = true, want false", tt.err)
			}
		})
	}
}

func TestStatusCodeOf(t *testing.T) {
	type withStatusCode struct{ StatusCode int }
	type withStatus struct{ Status int }
	type withHTTPStatus struct{ HTTPStatus int32 }
	type withStringStatus struct{ Status string }
	type noStatus struct{ Message string }

	tests := []struct {
		name     string
		in       any
		wantCode int
		wantOK   bool
	}{
		{name: "nil", in: nil, wantCode: 0, wantOK: false},
		{name: "StatusCode value", in: withStatusCode{StatusCode: 404}, wantCode: 404, wantOK: true},
		{name: "StatusCode pointer", in: &withStatusCode{StatusCode: 404}, wantCode: 404, wantOK: true},
		{name: "Status field", in: withStatus{Status: 500}, wantCode: 500, wantOK: true},
		{name: "HTTPStatus int32", in: withHTTPStatus{HTTPStatus: 404}, wantCode: 404, wantOK: true},
		{name: "string status ignored", in: withStringStatus{Status: "404"}, wantCode: 0, wantOK: false},
		{name: "no status field", in: noStatus{Message: "x"}, wantCode: 0, wantOK: false},
		{name: "nil pointer", in: (*withStatusCode)(nil), wantCode: 0, wantOK: false},
		{name: "non-struct", in: 404, wantCode: 0, wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, ok := statusCodeOf(tt.in)
			if code != tt.wantCode || ok != tt.wantOK {
				t.Fatalf("statusCodeOf(%#v) = (%d, %v), want (%d, %v)", tt.in, code, ok, tt.wantCode, tt.wantOK)
			}
		})
	}
}
