package meshapi

import (
	"reflect"
	"testing"
)

// TestRerankResourceIsNotExposed guards that the removed rerank operation does
// not come back as a resource on Client.
func TestRerankResourceIsNotExposed(t *testing.T) {
	tests := []struct {
		name  string
		field string
	}{
		{name: "singular resource", field: "Rerank"},
		{name: "plural resource", field: "Reranks"},
		{name: "reranker resource", field: "Reranker"},
	}

	clientType := reflect.TypeOf(Client{})
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := clientType.FieldByName(tc.field); ok {
				t.Fatalf("Client exposes field %q, but the rerank operation was removed in %s", tc.field, rerankRemovedInSpecVersion)
			}
		})
	}
}

// TestRerankRemovedInSpecVersion pins the spec version that removed rerank.
func TestRerankRemovedInSpecVersion(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "removal version", want: "v1.0.509"},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if rerankRemovedInSpecVersion != tc.want {
				t.Fatalf("rerankRemovedInSpecVersion = %q, want %q", rerankRemovedInSpecVersion, tc.want)
			}
		})
	}
}
