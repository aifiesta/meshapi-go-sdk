package meshapi

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
)

// ModelsResource provides access to the /v1/models endpoints.
type ModelsResource struct {
	http *httpClient
}

// ---------------------------------------------------------------------------
// Model parameters (GET /v1/models/{model_id}/parameters)
// ---------------------------------------------------------------------------

// Parameter support levels reported by GET /v1/models/{model_id}/parameters.
const (
	// ParameterSupportAll means every provider of the model supports the parameter.
	ParameterSupportAll = "all"
	// ParameterSupportSome means only some providers of the model support the parameter.
	ParameterSupportSome = "some"
	// ParameterSupportNone means no provider of the model supports the parameter.
	ParameterSupportNone = "none"
	// ParameterSupportUnknown means no provider of the model has a verdict for
	// the parameter. An unknown parameter names no provider.
	ParameterSupportUnknown = "unknown"
)

// ModelParameter describes one parameter of a model's request surface.
type ModelParameter struct {
	// Name is the parameter name, e.g. "temperature".
	Name string `json:"name"`
	// Description is a human-readable description of the parameter.
	Description string `json:"description,omitempty"`
	// Schema is the JSON schema of the parameter's value.
	Schema json.RawMessage `json:"schema,omitempty"`
	// Defaults maps an endpoint to the value assumed when the request omits
	// the parameter.
	Defaults map[string]json.RawMessage `json:"defaults,omitempty"`
	// Endpoints lists how the parameter is spelled on each endpoint.
	Endpoints json.RawMessage `json:"endpoints,omitempty"`
	// Support is one of ParameterSupportAll, ParameterSupportSome,
	// ParameterSupportNone or ParameterSupportUnknown.
	Support string `json:"support"`
	// Providers lists the providers that support the parameter.
	Providers []string `json:"providers,omitempty"`
}

// ModelParameters is the response of GET /v1/models/{model_id}/parameters.
type ModelParameters struct {
	// ModelID is the model the parameters belong to.
	ModelID string `json:"model_id,omitempty"`
	// Published reports whether the parameter reference is published.
	Published bool `json:"published"`
	// Parameters lists every parameter of the model's surface.
	Parameters []ModelParameter `json:"parameters"`
}

// List returns all available models. Pass optional params to filter by free,
// type, or provider.
func (r *ModelsResource) List(ctx context.Context, params ListModelsParams) ([]ModelInfo, error) {
	qs := url.Values{}
	if params.Free != nil {
		if *params.Free {
			qs.Set("free", "true")
		} else {
			qs.Set("free", "false")
		}
	}
	if params.Type != nil {
		qs.Set("type", *params.Type)
	}
	if params.Provider != nil {
		qs.Set("provider", *params.Provider)
	}
	var models []ModelInfo
	if err := r.http.get(ctx, "/v1/models", qs, &models); err != nil {
		return nil, err
	}
	return models, nil
}

// Free returns only free-tier models.
//
// Convenience wrapper over List with Free=true. The backend's /v1/models/free
// shortcut was removed in favour of the ?free= query parameter; this method
// stays so callers don't have to change.
func (r *ModelsResource) Free(ctx context.Context) ([]ModelInfo, error) {
	free := true
	return r.List(ctx, ListModelsParams{Free: &free})
}

// Paid returns only paid-tier models.
//
// Convenience wrapper over List with Free=false — see Free.
func (r *ModelsResource) Paid(ctx context.Context) ([]ModelInfo, error) {
	free := false
	return r.List(ctx, ListModelsParams{Free: &free})
}

// Search returns a paginated, filtered page of the model catalog (DB-only).
func (r *ModelsResource) Search(ctx context.Context, params ModelSearchParams) (*ModelsPage, error) {
	return r.search(ctx, params, nil)
}

// SearchWithParameters is Search with one or more ?parameter= filters.
//
// A model matches only when its supported_parameters holds every name given
// (AND, unlike the other list filters). Names are case-insensitive. An
// unknown name matches nothing and still returns a 200 with an empty page.
func (r *ModelsResource) SearchWithParameters(ctx context.Context, params ModelSearchParams, parameters ...string) (*ModelsPage, error) {
	return r.search(ctx, params, parameters)
}

func (r *ModelsResource) search(ctx context.Context, params ModelSearchParams, parameters []string) (*ModelsPage, error) {
	var page ModelsPage
	if err := r.http.get(ctx, "/v1/models/search", modelSearchQuery(params, parameters), &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// modelSearchQuery builds the query string for GET /v1/models/search.
func modelSearchQuery(params ModelSearchParams, parameters []string) url.Values {
	qs := url.Values{}
	if params.Q != nil {
		qs.Set("q", *params.Q)
	}
	if params.Free != nil {
		qs.Set("free", strconv.FormatBool(*params.Free))
	}
	if params.Discounted != nil {
		qs.Set("discounted", strconv.FormatBool(*params.Discounted))
	}
	for _, m := range params.InputModality {
		qs.Add("input_modality", m)
	}
	for _, m := range params.OutputModality {
		qs.Add("output_modality", m)
	}
	for _, b := range params.Brand {
		qs.Add("brand", b)
	}
	for _, p := range parameters {
		if p == "" {
			continue
		}
		qs.Add("parameter", p)
	}
	if params.Sort != nil {
		qs.Set("sort", *params.Sort)
	}
	if params.Order != nil {
		qs.Set("order", *params.Order)
	}
	if params.Limit != nil {
		qs.Set("limit", strconv.Itoa(*params.Limit))
	}
	if params.Offset != nil {
		qs.Set("offset", strconv.Itoa(*params.Offset))
	}
	return qs
}

// Get returns a single model's detail by id (e.g. "openai/gpt-4o").
// The modelID may contain slashes (which are preserved); other special
// characters are percent-encoded per segment.
func (r *ModelsResource) Get(ctx context.Context, modelID string) (*ModelInfo, error) {
	var m ModelInfo
	if err := r.http.get(ctx, modelPath(modelID), nil, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Parameters returns every parameter of a model's surface: description,
// value schema, per-endpoint defaults and spellings, and which providers
// support it. The names with Support == ParameterSupportAll equal the
// model's supported_parameters.
func (r *ModelsResource) Parameters(ctx context.Context, modelID string) (*ModelParameters, error) {
	var out ModelParameters
	if err := r.http.get(ctx, modelPath(modelID)+"/parameters", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// modelPath returns /v1/models/{modelID}. Each path segment is escaped
// individually so that "/" in the model ID remains a literal slash (required
// for "brand/model" style IDs) while other reserved characters like spaces,
// %, ?, # are properly escaped.
func modelPath(modelID string) string {
	segments := strings.Split(modelID, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return "/v1/models/" + strings.Join(segments, "/")
}
