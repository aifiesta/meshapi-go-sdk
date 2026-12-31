package meshapi

import (
	"reflect"
	"strings"
	"testing"
)

// TestRerank_NoTypedSurface checks that the client exposes no rerank field or
// method, since the rerank response schemas were removed from the contract.
func TestRerank_NoTypedSurface(t *testing.T) {
	clientType := reflect.TypeOf(Client{})
	clientPtrType := reflect.TypeOf(&Client{})

	tests := []struct {
		name string
		check func() (string, bool)
	}{
		{
			name: "no Rerank field on Client",
			check: func() (string, bool) {
				for i := 0; i < clientType.NumField(); i++ {
					f := clientType.Field(i)
					if strings.Contains(strings.ToLower(f.Name), "rerank") {
						return f.Name, false
					}
				}
				return "", true
			},
		},
		{
			name: "no Rerank method on *Client",
			check: func() (string, bool) {
				for i := 0; i < clientPtrType.NumMethod(); i++ {
					m := clientPtrType.Method(i)
					if strings.Contains(strings.ToLower(m.Name), "rerank") {
						return m.Name, false
					}
				}
				return "", true
			},
		},
		{
			name: "rerank path constant is the documented path",
			check: func() (string, bool) {
				return rerankPath, rerankPath == "/v1/rerank"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok := tc.check(); !ok {
				t.Fatalf("unexpected rerank surface: %q", got)
			}
		})
	}
}
