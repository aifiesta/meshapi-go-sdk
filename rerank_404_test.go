package meshapi

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// TestRerankSchemasRemoved guards the v1.0.489 contract: the public spec no
// longer defines RerankResponse, RerankResult, RerankSpan or RerankUsage, and
// POST /v1/rerank no longer documents a 404 response. The SDK must not declare
// Go types for these removed schemas.
func TestRerankSchemasRemoved(t *testing.T) {
	declared := declaredTypeNames(t)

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
			if declared[tc.schema] {
				t.Fatalf("type %s is declared, but the schema was removed from the public API", tc.schema)
			}
		})
	}
}

// declaredTypeNames parses the non-test Go files in the package directory and
// returns the set of top-level type names they declare.
func declaredTypeNames(t *testing.T) map[string]bool {
	t.Helper()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package dir: %v", err)
	}

	fset := token.NewFileSet()
	names := make(map[string]bool)
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", n, err)
		}
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					names[ts.Name.Name] = true
				}
			}
		}
	}
	return names
}
