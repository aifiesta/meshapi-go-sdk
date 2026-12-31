package meshapi

import (
	"context"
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

// Parameter support values reported by GET /v1/models/{model_id}/parameters.
const (
	// ParameterSupportAll means every provider of the model supports the parameter.
	ParameterSupportAll = "all"
	// ParameterSupportSome means at least one, but not every, provider supports it.
	ParameterSupportSome = "some"
	// ParameterSupportNone means no provider of the model supports it.
	ParameterSupportNone = "none"
	// ParameterSupportUnknown means no provider of the model has a verdict for
	// the parameter. An unknown parameter names no provider.
	ParameterSupportUnknown = "unknown"
)

// ModelParameter describes one parameter of a model's request surface.
type ModelParameter struct {
	// Name is the parameter name.
	Name string `json:"name"`
	// Description explains what the parameter does.
	Description string `json:"description,omitempty"`
	// Schema is the JSON schema of the parameter's value.
	Schema map[string]any `json:"schema,omitempty"`
	// Defaults maps an endpoint to the value assumed when a request omits
	// the parameter.
	Defaults map[string]any `json:"defaults,omitempty"`
	// Endpoints maps an endpoint to the spelling it uses for the parameter.
	Endpoints map[string]string `json:"endpoints,omitempty"`
	// Support is one of the ParameterSupport* constants.
	Support string `json:"support"`
	// Providers lists the providers that support the parameter.
	Providers []string `json:"providers,omitempty"`
}

// ModelParameters is the response of GET /v1/models/{model_id}/parameters.
type ModelParameters struct {
	// ModelID is the model the parameters belong to.
	ModelID string `json:"model_id,omitempty"`
	// Published reports whether the parameter matrix is published.
	Published bool `json:"published"`
	// Parameters lists every parameter of the model's surface.
	Parameters []ModelParameter `json:"parameters"`
}

// ProviderDiscount is the optional pricing.provider_discount object on model
// listings. It names the provider a request goes to first when that provider
// gives the caller a deal above the published discount_pct (or when none is
// published). Listed rates are not lowered by it.
type ProviderDiscount struct {
	// Provider is the provider slug, as exposed by /v1/models/{id}/providers.
	Provider string `json:"provider"`
	// DiscountPct is the provider-scoped discount as a decimal string, e.g. "10.00".
	DiscountPct string `json:"discount_pct"`
}

// modelPath builds a /v1/models/... path for modelID, keeping "/" in the id
// as a literal slash and percent-encoding each segment. suffix is appended
// verbatim (e.g. "/parameters").
func modelPath(modelID, suffix string) string {
	segments := strings.Split(modelID, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return "/v1/models/" + strings.Join(segments, "/") + suffix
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
	var page ModelsPage
	if err := r.http.get(ctx, "/v1/models/search", qs, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// Get returns a single model's detail by id (e.g. "openai/gpt-4o").
// The modelID may contain slashes (which are preserved); other special
// characters are percent-encoded per segment.
func (r *ModelsResource) Get(ctx context.Context, modelID string) (*ModelInfo, error) {
	var m ModelInfo
	if err := r.http.get(ctx, modelPath(modelID, ""), nil, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Parameters returns every parameter of a model's surface via
// GET /v1/models/{model_id}/parameters: description, value schema, defaults,
// endpoint spellings and which providers support each one. The names with
// Support == ParameterSupportAll equal the model's supported_parameters.
func (r *ModelsResource) Parameters(ctx context.Context, modelID string) (*ModelParameters, error) {
	var p ModelParameters
	if err := r.http.get(ctx, modelPath(modelID, "/parameters"), nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
