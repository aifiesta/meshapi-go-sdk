package meshapi

import (
	"reflect"
	"strings"
	"testing"
)

func TestRerankRemoved_NoClientSurface(t *testing.T) {
	clientType := reflect.TypeOf((*Client)(nil)).Elem()
	clientPtrType := reflect.TypeOf((*Client)(nil))

	for _, name := range removedRerankClientMembers {
		name := name
		t.Run(name, func(t *testing.T) {
			if _, ok := clientType.FieldByName(name); ok {
				t.Errorf("Client has field %q, but %s is not part of the public contract", name, removedRerankPath)
			}
			if _, ok := clientPtrType.MethodByName(name); ok {
				t.Errorf("*Client has method %q, but %s is not part of the public contract", name, removedRerankPath)
			}
		})
	}
}

func TestRerankRemoved_SchemaList(t *testing.T) {
	tests := []struct {
		name   string
		schema string
	}{
		{name: "response", schema: "RerankResponse"},
		{name: "result", schema: "RerankResult"},
		{name: "span", schema: "RerankSpan"},
		{name: "usage", schema: "RerankUsage"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			found := false
			for _, s := range removedRerankSchemas {
				if s == tc.schema {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("removedRerankSchemas is missing %q", tc.schema)
			}
		})
	}

	if len(removedRerankSchemas) != len(tests) {
		t.Errorf("removedRerankSchemas has %d entries, want %d", len(removedRerankSchemas), len(tests))
	}
}

func TestRerankRemoved_Path(t *testing.T) {
	if removedRerankPath != "/v1/rerank" {
		t.Errorf("removedRerankPath = %q, want %q", removedRerankPath, "/v1/rerank")
	}
	if !strings.HasPrefix(removedRerankPath, "/v1/") {
		t.Errorf("removedRerankPath %q is not a /v1 path", removedRerankPath)
	}
}
