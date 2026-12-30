package meshapi

import (
	"context"
	"net/url"
	"testing"
)

func TestMemoryPaths(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"bindings", memoryBindingsPath, "/v1/memories/bindings"},
		{"preview", memoryBindingsPreviewPath, "/v1/memories/bindings/preview"},
		{"binding", memoryBindingPath("bind_1"), "/v1/memories/bindings/bind_1"},
		{"binding escaped", memoryBindingPath("a/b"), "/v1/memories/bindings/a%2Fb"},
		{"copy to org", memoryCopyToOrgPath("my-notes"), "/v1/memories/my-notes/copy-to-org"},
		{"copy to org escaped", memoryCopyToOrgPath("my notes"), "/v1/memories/my%20notes/copy-to-org"},
		{"bindings query", withQuery(memoryBindingsPath, url.Values{"limit": {"5"}}), "/v1/memories/bindings?limit=5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestMemoriesRejectEmptyIDs(t *testing.T) {
	r := &MemoriesResource{}
	ctx := context.Background()
	tests := []struct {
		name string
		call func() error
	}{
		{"DeleteBinding", func() error { _, err := r.DeleteBinding(ctx, ""); return err }},
		{"DeleteBinding blank", func() error { _, err := r.DeleteBinding(ctx, " "); return err }},
		{"CopyToOrg", func() error { _, err := r.CopyToOrg(ctx, "", nil); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); err == nil {
				t.Fatal("expected an error for an empty id")
			}
		})
	}
}
