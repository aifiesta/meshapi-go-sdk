package meshapi

import (
	"context"
	"net/url"
)

// ---------------------------------------------------------------------------
// Model catalog types (GET /v1/models)
// ---------------------------------------------------------------------------

// ModelProviderOut describes one provider offering that serves a model.
type ModelProviderOut struct {
	// Provider is the provider slug serving this offering.
	Provider string `json:"provider"`

	// SupportedParameters lists the request parameters this provider offering
	// accepts for the model. It is nil when the catalog does not publish
	// parameter support for the offering.
	SupportedParameters []string `json:"supported_parameters,omitempty"`
}

// SupportsParameter reports whether the provider offering lists name in
// SupportedParameters. It returns false when the list is not published.
func (p ModelProviderOut) SupportsParameter(name string) bool {
	return containsParameter(p.SupportedParameters, name)
}

// ModelOut is a single entry in the model catalog.
type ModelOut struct {
	ID            string             `json:"id"`
	Object        string             `json:"object,omitempty"`
	Created       int64              `json:"created,omitempty"`
	OwnedBy       string             `json:"owned_by,omitempty"`
	Name          string             `json:"name,omitempty"`
	ContextLength int                `json:"context_length,omitempty"`
	Providers     []ModelProviderOut `json:"providers,omitempty"`

	// SupportedParameters lists the request parameters the model accepts.
	// It is nil when the catalog does not publish parameter support for the
	// model.
	SupportedParameters []string `json:"supported_parameters,omitempty"`
}

// SupportsParameter reports whether the model lists name in
// SupportedParameters. It returns false when the list is not published.
func (m ModelOut) SupportsParameter(name string) bool {
	return containsParameter(m.SupportedParameters, name)
}

// ModelList is the response body of GET /v1/models.
type ModelList struct {
	Object string     `json:"object,omitempty"`
	Data   []ModelOut `json:"data"`
}

func containsParameter(params []string, name string) bool {
	for _, p := range params {
		if p == name {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// ModelsResource
// ---------------------------------------------------------------------------

// ModelsResource provides access to the /v1/models endpoint.
type ModelsResource struct {
	http *httpClient
}

// List returns the model catalog from GET /v1/models.
//
// Each ModelOut and ModelProviderOut may carry SupportedParameters, which
// lists the request parameters the model or provider offering accepts.
func (r *ModelsResource) List(ctx context.Context) (*ModelList, error) {
	var out ModelList
	if err := r.http.get(ctx, "/v1/models", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve returns a single model from GET /v1/models/{id}.
func (r *ModelsResource) Retrieve(ctx context.Context, id string) (*ModelOut, error) {
	var out ModelOut
	if err := r.http.get(ctx, "/v1/models/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
