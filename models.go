package meshapi

import (
	"context"
	"net/url"
)

// ---------------------------------------------------------------------------
// Models: /v1/models
// ---------------------------------------------------------------------------

// ModelOut is one model in the catalog returned by GET /v1/models and
// GET /v1/models/{id}.
type ModelOut struct {
	ID            string         `json:"id"`
	Object        string         `json:"object,omitempty"`
	Created       int64          `json:"created,omitempty"`
	OwnedBy       string         `json:"owned_by,omitempty"`
	Name          string         `json:"name,omitempty"`
	ContextLength *int           `json:"context_length,omitempty"`
	Pricing       map[string]any `json:"pricing,omitempty"`

	// SupportedParameters lists the request parameters that every active
	// provider of this model supports. It is nil when the list is not
	// published or any provider's list is incomplete.
	SupportedParameters []string `json:"supported_parameters,omitempty"`
}

// ModelProviderOut is one provider row returned by
// GET /v1/models/{id}/providers.
type ModelProviderOut struct {
	Provider      string         `json:"provider"`
	Model         string         `json:"model,omitempty"`
	ContextLength *int           `json:"context_length,omitempty"`
	Pricing       map[string]any `json:"pricing,omitempty"`

	// SupportedParameters lists the request parameters this provider
	// supports for the model. It is nil when the list is not published.
	SupportedParameters []string `json:"supported_parameters,omitempty"`
}

// ModelList is the response body of GET /v1/models.
type ModelList struct {
	Object string     `json:"object,omitempty"`
	Data   []ModelOut `json:"data"`
}

// ModelProviderList is the response body of GET /v1/models/{id}/providers.
type ModelProviderList struct {
	Object string             `json:"object,omitempty"`
	Data   []ModelProviderOut `json:"data"`
}

// ModelsResource accesses the model catalog.
type ModelsResource struct {
	http *httpClient
}

// List returns the model catalog.
//
//	models, err := client.Models.List(ctx)
//	for _, m := range models.Data {
//		fmt.Println(m.ID, m.SupportedParameters)
//	}
func (r *ModelsResource) List(ctx context.Context) (*ModelList, error) {
	var out ModelList
	if err := r.http.get(ctx, "/v1/models", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns a single model by id, for example "openai/gpt-4o-mini".
func (r *ModelsResource) Get(ctx context.Context, id string) (*ModelOut, error) {
	var out ModelOut
	if err := r.http.get(ctx, "/v1/models/"+url.PathEscape(id), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Providers returns every provider row for a model, each with its own
// SupportedParameters list.
func (r *ModelsResource) Providers(ctx context.Context, id string) (*ModelProviderList, error) {
	var out ModelProviderList
	if err := r.http.get(ctx, "/v1/models/"+url.PathEscape(id)+"/providers", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SupportsParameter reports whether name appears in the model's published
// SupportedParameters list. It returns false when the list is nil.
func (m ModelOut) SupportsParameter(name string) bool {
	return containsParam(m.SupportedParameters, name)
}

// SupportsParameter reports whether name appears in the provider's published
// SupportedParameters list. It returns false when the list is nil.
func (p ModelProviderOut) SupportsParameter(name string) bool {
	return containsParam(p.SupportedParameters, name)
}

func containsParam(list []string, name string) bool {
	for _, p := range list {
		if p == name {
			return true
		}
	}
	return false
}
