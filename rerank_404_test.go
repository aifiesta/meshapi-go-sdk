package meshapi

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// TestClient_HasNoRerankResource pins that the Client exposes no rerank
// surface now that the rerank schemas are removed from the public spec.
func TestClient_HasNoRerankResource(t *testing.T) {
	clientType := reflect.TypeOf(Client{})

	tests := []struct {
		name  string
		field string
	}{
		{name: "singular resource", field: "Rerank"},
		{name: "plural resource", field: "Reranks"},
		{name: "lowercase resource", field: "rerank"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := clientType.FieldByName(tt.field); ok {
				t.Fatalf("Client must not expose a %q field: rerank is removed from the public API", tt.field)
			}
		})
	}
}

// TestRerankRemoval_Constants checks the recorded removal metadata.
func TestRerankRemoval_Constants(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "spec version", got: specVersionRerankRemoved, want: "v1.0.532"},
		{name: "removed path", got: removedRerankPath, want: "/v1/rerank"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

// TestSpecVersionFile_MatchesRerankRemoval checks that the pinned spec
// version is at least the one that removed rerank. It is skipped when the
// version file is not next to the package.
func TestSpecVersionFile_MatchesRerankRemoval(t *testing.T) {
	raw, err := os.ReadFile(".meshapi-spec-version")
	if err != nil {
		t.Skipf("spec version file not found: %v", err)
	}
	got := strings.TrimSpace(string(raw))
	if got != specVersionRerankRemoved {
		t.Fatalf("spec version = %q, want %q", got, specVersionRerankRemoved)
	}
}
