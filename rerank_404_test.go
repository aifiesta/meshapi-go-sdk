package meshapi

import (
	"errors"
	"testing"
)

func TestCheckRemovedOperation(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   error
	}{
		{name: "post rerank is refused", method: "POST", path: "/v1/rerank", want: ErrRerankRemoved},
		{name: "lowercase method is refused", method: "post", path: "/v1/rerank", want: ErrRerankRemoved},
		{name: "trailing slash is refused", method: "POST", path: "/v1/rerank/", want: ErrRerankRemoved},
		{name: "query string is refused", method: "POST", path: "/v1/rerank?x=1", want: ErrRerankRemoved},
		{name: "get rerank is not matched", method: "GET", path: "/v1/rerank", want: nil},
		{name: "chat completions is allowed", method: "POST", path: "/v1/chat/completions", want: nil},
		{name: "models listing is allowed", method: "GET", path: "/v1/models", want: nil},
		{name: "similar prefix is allowed", method: "POST", path: "/v1/reranker", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkRemovedOperation(tt.method, tt.path)
			if tt.want == nil {
				if got != nil {
					t.Fatalf("checkRemovedOperation(%q, %q) = %v, want nil", tt.method, tt.path, got)
				}
				return
			}
			if !errors.Is(got, tt.want) {
				t.Fatalf("checkRemovedOperation(%q, %q) = %v, want %v", tt.method, tt.path, got, tt.want)
			}
		})
	}
}

func TestErrRerankRemovedMessage(t *testing.T) {
	if ErrRerankRemoved.Error() == "" {
		t.Fatal("ErrRerankRemoved has an empty message")
	}
}
