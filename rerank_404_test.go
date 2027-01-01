package meshapi

import (
	"reflect"
	"testing"
)

// TestRerankSurfaceRemoved checks that Client exposes no rerank resource now
// that the rerank schemas are removed from the API.
func TestRerankSurfaceRemoved(t *testing.T) {
	clientType := reflect.TypeOf((*Client)(nil)).Elem()

	tests := []struct {
		name  string
		field string
	}{
		{name: "no Rerank field", field: "Rerank"},
		{name: "no Reranks field", field: "Reranks"},
		{name: "no Reranker field", field: "Reranker"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := clientType.FieldByName(tt.field); ok {
				t.Fatalf("Client has field %q; the rerank surface was removed in v1.0.533", tt.field)
			}
			if _, ok := reflect.PointerTo(clientType).MethodByName(tt.field); ok {
				t.Fatalf("Client has method %q; the rerank surface was removed in v1.0.533", tt.field)
			}
		})
	}
}

func TestRemovedRerankPath(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "path value", got: removedRerankPath, want: "/v1/rerank"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}
