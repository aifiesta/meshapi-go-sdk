package meshapi

import (
	"context"
	"net/url"
	"strings"
)

// ---------------------------------------------------------------------------
// Model catalog types
// ---------------------------------------------------------------------------

// ModelOut is one entry of the model catalog returned by GET /v1/models and
// GET /v1/models/{model_id}.
type ModelOut struct {
	ID      string `json:"id"`
	Object  string `json:"object,omitempty"`
	Created int64  `json:"created,omitempty"`
	OwnedBy string `json:"owned_by,omitempty"`
	Name    string `json:"name,omitempty"`

	// SupportedParameters lists the request parameters that every active
	// provider of this model supports.
	//
	// A nil slice means the list is not published for this model (for
	// example while a provider's list is incomplete). A non-nil empty slice
	// means the list is known and empty. Use SupportsParameter to tell the
	// two cases apart.
	SupportedParameters []string `json:"supported_parameters"`
}

// SupportsParameter reports whether name appears in SupportedParameters.
// known is false when the model carries no published list, in which case
// supported is always false and callers should not treat the parameter as
// refused.
func (m ModelOut) SupportsParameter(name string) (supported bool, known bool) {
	return containsParameter(m.SupportedParameters, name)
}

// ModelProviderOut is one provider row returned by
// GET /v1/models/{model_id}/providers.
type ModelProviderOut struct {
	Provider string `json:"provider"`
	Model    string `json:"model,omitempty"`

	// SupportedParameters lists the request parameters this provider
	// supports for the model. A nil slice means the list is not published
	// for this provider.
	SupportedParameters []string `json:"supported_parameters"`
}

// SupportsParameter reports whether name appears in this provider's
// SupportedParameters. known is false when the provider carries no
// published list.
func (p ModelProviderOut) SupportsParameter(name string) (supported bool, known bool) {
	return containsParameter(p.SupportedParameters, name)
}

func containsParameter(list []string, name string) (bool, bool) {
	if list == nil {
		return false, false
	}
	for _, p := range list {
		if p == name {
			return true, true
		}
	}
	return false, true
}

// ModelList is the response envelope of GET /v1/models.
type ModelList struct {
	Object string     `json:"object,omitempty"`
	Data   []ModelOut `json:"data"`
}

// ModelProviderList is the response envelope of
// GET /v1/models/{model_id}/providers.
type ModelProviderList struct {
	Object string             `json:"object,omitempty"`
	Data   []ModelProviderOut `json:"data"`
}

// ---------------------------------------------------------------------------
// Models resource
// ---------------------------------------------------------------------------

// ModelsResource wraps the /v1/models endpoints.
type ModelsResource struct {
	http *httpClient
}

// List returns the model catalog from GET /v1/models. Each model carries
// SupportedParameters when the catalog publishes it.
func (r *ModelsResource) List(ctx context.Context) (*ModelList, error) {
	var out ModelList
	if err := r.http.get(ctx, "/v1/models", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a single model from GET /v1/models/{model_id}.
func (r *ModelsResource) Get(ctx context.Context, modelID string) (*ModelOut, error) {
	var out ModelOut
	if err := r.http.get(ctx, "/v1/models/"+escapeModelID(modelID), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListProviders returns the provider rows for a model from
// GET /v1/models/{model_id}/providers. Each row carries that provider's own
// SupportedParameters when published.
func (r *ModelsResource) ListProviders(ctx context.Context, modelID string) (*ModelProviderList, error) {
	var out ModelProviderList
	if err := r.http.get(ctx, "/v1/models/"+escapeModelID(modelID)+"/providers", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// escapeModelID escapes each segment of a model id such as
// "openai/gpt-4o-mini" while keeping the separating slashes.
func escapeModelID(id string) string {
	parts := strings.Split(id, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}
