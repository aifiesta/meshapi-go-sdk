package meshapi

import (
	"context"
	"encoding/json"
	"net/url"
)

// MemoriesResource groups the memory binding and copy endpoints under /v1/memories.
type MemoriesResource struct {
	http *httpClient
}

const (
	memoryBindingsPath        = "/v1/memories/bindings"
	memoryBindingsPreviewPath = "/v1/memories/bindings/preview"
)

func memoryBindingPath(bindingID string) string {
	return memoryBindingsPath + "/" + url.PathEscape(bindingID)
}

func memoryCopyToOrgPath(slugOrID string) string {
	return "/v1/memories/" + url.PathEscape(slugOrID) + "/copy-to-org"
}

// ListBindings lists memory bindings.
//
// GET /v1/memories/bindings. query is optional.
func (r *MemoriesResource) ListBindings(ctx context.Context, query url.Values) (json.RawMessage, error) {
	var out json.RawMessage
	if err := r.http.get(ctx, withQuery(memoryBindingsPath, query), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateBinding creates a memory binding.
//
// POST /v1/memories/bindings.
func (r *MemoriesResource) CreateBinding(ctx context.Context, body any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	var out json.RawMessage
	if err := r.http.post(ctx, memoryBindingsPath, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// PreviewBinding previews a memory binding without creating it.
//
// POST /v1/memories/bindings/preview.
func (r *MemoriesResource) PreviewBinding(ctx context.Context, body any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	var out json.RawMessage
	if err := r.http.post(ctx, memoryBindingsPreviewPath, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteBinding deletes a memory binding.
//
// DELETE /v1/memories/bindings/{binding_id}.
func (r *MemoriesResource) DeleteBinding(ctx context.Context, bindingID string) (json.RawMessage, error) {
	if err := requireID("binding_id", bindingID); err != nil {
		return nil, err
	}
	var out json.RawMessage
	if err := r.http.delete(ctx, memoryBindingPath(bindingID), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CopyToOrg copies a memory to the organization.
//
// POST /v1/memories/{slug_or_id}/copy-to-org. Pass nil to send an empty object.
func (r *MemoriesResource) CopyToOrg(ctx context.Context, slugOrID string, body any) (json.RawMessage, error) {
	if err := requireID("slug_or_id", slugOrID); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	var out json.RawMessage
	if err := r.http.post(ctx, memoryCopyToOrgPath(slugOrID), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}
