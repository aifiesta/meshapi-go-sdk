package meshapi

import (
	"reflect"
	"testing"
)

func TestRemovedEndpoints_NotExposedOnClient(t *testing.T) {
	clientType := reflect.TypeOf(Client{})

	tests := []struct {
		name     string
		endpoint removedEndpoint
	}{}
	for _, ep := range removedEndpoints {
		tests = append(tests, struct {
			name     string
			endpoint removedEndpoint
		}{name: ep.Method + " " + ep.Path, endpoint: ep})
	}

	if len(tests) == 0 {
		t.Fatal("expected at least one removed endpoint")
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.endpoint.ClientField == "" {
				t.Fatalf("removed endpoint %s has no ClientField", tc.name)
			}
			if _, ok := clientType.FieldByName(tc.endpoint.ClientField); ok {
				t.Errorf("Client exposes field %q for removed endpoint %s", tc.endpoint.ClientField, tc.name)
			}
			if tc.endpoint.SpecVersion == "" {
				t.Errorf("removed endpoint %s has no SpecVersion", tc.name)
			}
		})
	}
}

func TestRemovedEndpoints_Rerank(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   bool
	}{
		{name: "rerank is removed", method: "POST", path: "/v1/rerank", want: true},
		{name: "chat is not removed", method: "POST", path: "/v1/chat/completions", want: false},
		{name: "models is not removed", method: "GET", path: "/v1/models", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := false
			for _, ep := range removedEndpoints {
				if ep.Method == tc.method && ep.Path == tc.path {
					got = true
				}
			}
			if got != tc.want {
				t.Errorf("removed(%s %s) = %v, want %v", tc.method, tc.path, got, tc.want)
			}
		})
	}
}
