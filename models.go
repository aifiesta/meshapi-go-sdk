package meshapi

import (
	"context"
	"net/url"
)

// ModelsResource provides access to the /v1/models endpoints.
type ModelsResource struct {
	http *httpClient
}

// List returns the model catalog from GET /v1/models.
func (r *ModelsResource) List(ctx context.Context) (*ModelList, error) {
	var out ModelList
	if err := r.http.get(ctx, "/v1/models", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProviderParameterSupport lists the request parameters one provider
// accepts for a model.
type ProviderParameterSupport struct {
	// Provider is the provider slug serving the model.
	Provider string `json:"provider"`
	// SupportedParameters lists the request parameters this provider accepts.
	SupportedParameters []string `json:"supported_parameters,omitempty"`
}

// ModelParameterSupport describes which request parameters a model accepts,
// as published in the supported_parameters field of GET /v1/models.
type ModelParameterSupport struct {
	// ID is the model id.
	ID string `json:"id"`
	// SupportedParameters lists the request parameters the model accepts.
	SupportedParameters []string `json:"supported_parameters,omitempty"`
	// Providers lists per-provider parameter support, when published.
	Providers []ProviderParameterSupport `json:"providers,omitempty"`
}

// Supports reports whether the model accepts the named request parameter.
func (m ModelParameterSupport) Supports(param string) bool {
	for _, p := range m.SupportedParameters {
		if p == param {
			return true
		}
	}
	return false
}

type modelParameterSupportList struct {
	Data []ModelParameterSupport `json:"data"`
}

// SupportedParameters returns the request parameters each catalog model
// accepts, read from the supported_parameters field of GET /v1/models.
// Models that publish no parameters are returned with an empty list.
func (r *ModelsResource) SupportedParameters(ctx context.Context) ([]ModelParameterSupport, error) {
	var out modelParameterSupportList
	if err := r.http.get(ctx, "/v1/models", &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// SupportedParametersFor returns parameter support for a single model id
// from the catalog. It returns nil when the id is not listed.
func (r *ModelsResource) SupportedParametersFor(ctx context.Context, modelID string) (*ModelParameterSupport, error) {
	all, err := r.SupportedParameters(ctx)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].ID == modelID {
			return &all[i], nil
		}
	}
	return nil, nil
}

var _ = url.PathEscape
