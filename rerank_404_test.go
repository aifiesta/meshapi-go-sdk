package meshapi

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type openAPIDoc struct {
	Paths      map[string]map[string]json.RawMessage `json:"paths"`
	Components struct {
		Schemas map[string]json.RawMessage `json:"schemas"`
	} `json:"components"`
}

func loadContract(t *testing.T) openAPIDoc {
	t.Helper()
	raw, err := os.ReadFile("contract/openapi.public.json")
	if err != nil {
		t.Skipf("contract/openapi.public.json not available: %v", err)
	}
	var doc openAPIDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse contract: %v", err)
	}
	return doc
}

func TestRerankSchemasRemoved(t *testing.T) {
	doc := loadContract(t)
	tests := []struct {
		name   string
		schema string
	}{}
	for _, s := range removedRerankSchemas {
		tests = append(tests, struct {
			name   string
			schema string
		}{name: s, schema: s})
	}
	if len(tests) != 4 {
		t.Fatalf("expected 4 removed rerank schemas, got %d", len(tests))
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := doc.Components.Schemas[tc.schema]; ok {
				t.Errorf("schema %q should not be in the contract", tc.schema)
			}
		})
	}
}

func TestRerankPost404Removed(t *testing.T) {
	doc := loadContract(t)
	op, ok := doc.Paths[rerankPath]
	if !ok {
		return
	}
	post, ok := op["post"]
	if !ok {
		return
	}
	var body struct {
		Responses map[string]json.RawMessage `json:"responses"`
	}
	if err := json.Unmarshal(post, &body); err != nil {
		t.Fatalf("parse POST %s: %v", rerankPath, err)
	}
	tests := []struct {
		name   string
		status string
	}{
		{name: "404 not documented", status: "404"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := body.Responses[tc.status]; ok {
				t.Errorf("POST %s should not document %s", rerankPath, tc.status)
			}
		})
	}
}

func TestSpecVersionPinned(t *testing.T) {
	raw, err := os.ReadFile(".meshapi-spec-version")
	if err != nil {
		t.Skipf(".meshapi-spec-version not available: %v", err)
	}
	tests := []struct {
		name string
		want string
	}{
		{name: "matches SDK constant", want: specVersion},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := strings.TrimSpace(string(raw)); got != tc.want {
				t.Errorf("spec version = %q, want %q", got, tc.want)
			}
		})
	}
}
