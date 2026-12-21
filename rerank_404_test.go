package meshapi

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsRerankPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "exact", path: "/v1/rerank", want: true},
		{name: "trailing slash", path: "/v1/rerank/", want: true},
		{name: "query string", path: "/v1/rerank?debug=1", want: true},
		{name: "fragment", path: "/v1/rerank#x", want: true},
		{name: "shared prefix", path: "/v1/reranker", want: false},
		{name: "chat", path: "/v1/chat/completions", want: false},
		{name: "models", path: "/v1/models", want: false},
		{name: "empty", path: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRerankPath(tt.path); got != tt.want {
				t.Errorf("isRerankPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestCheckRemovedOperation(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		wantErr error
	}{
		{name: "post rerank", method: "POST", path: "/v1/rerank", wantErr: ErrRerankRemoved},
		{name: "lowercase method", method: "post", path: "/v1/rerank", wantErr: ErrRerankRemoved},
		{name: "get rerank", method: "GET", path: "/v1/rerank", wantErr: nil},
		{name: "post chat", method: "POST", path: "/v1/chat/completions", wantErr: nil},
		{name: "get models", method: "GET", path: "/v1/models", wantErr: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkRemovedOperation(tt.method, tt.path)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("checkRemovedOperation(%q, %q) = %v, want %v", tt.method, tt.path, err, tt.wantErr)
			}
			if tt.wantErr == nil && err != nil {
				t.Errorf("expected nil error, got %v", err)
			}
		})
	}
}

func TestErrRerankRemovedWrapping(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "direct", err: ErrRerankRemoved, want: true},
		{name: "wrapped", err: fmt.Errorf("call failed: %w", ErrRerankRemoved), want: true},
		{name: "other", err: errors.New("other"), want: false},
		{name: "nil", err: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, ErrRerankRemoved); got != tt.want {
				t.Errorf("errors.Is(%v, ErrRerankRemoved) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestErrRerankRemovedMessageNamesVersion(t *testing.T) {
	msg := ErrRerankRemoved.Error()
	for _, want := range []string{"rerank", rerankRemovedInSpec} {
		if !contains(msg, want) {
			t.Errorf("error message %q does not mention %q", msg, want)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
