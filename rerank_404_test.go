package meshapi

import (
	"os"
	"strings"
	"testing"
)

func TestRerankOperation(t *testing.T) {
	if rerankOperation != "POST /v1/rerank" {
		t.Fatalf("rerankOperation = %q, want %q", rerankOperation, "POST /v1/rerank")
	}
	if rerankRemovedStatus != 404 {
		t.Fatalf("rerankRemovedStatus = %d, want 404", rerankRemovedStatus)
	}
}

func TestIsRemovedRerankSchema(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "RerankResponse", want: true},
		{name: "RerankResult", want: true},
		{name: "RerankSpan", want: true},
		{name: "RerankUsage", want: true},
		{name: "SpeechRequest", want: false},
		{name: "ConnectionOut", want: false},
		{name: "rerankresponse", want: false},
		{name: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRemovedRerankSchema(tt.name); got != tt.want {
				t.Errorf("isRemovedRerankSchema(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestRemovedRerankSchemasCount(t *testing.T) {
	if got := len(removedRerankSchemas); got != 4 {
		t.Fatalf("len(removedRerankSchemas) = %d, want 4", got)
	}
}

func TestSpecVersionPinned(t *testing.T) {
	b, err := os.ReadFile(".meshapi-spec-version")
	if err != nil {
		t.Skipf("spec version file not readable: %v", err)
	}
	if got := strings.TrimSpace(string(b)); got != "v1.0.495" {
		t.Fatalf("spec version = %q, want %q", got, "v1.0.495")
	}
}
