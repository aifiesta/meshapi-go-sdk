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

// ModelSearchOption adds optional query parameters to a Search request on
// top of the fields in ModelSearchParams.
type ModelSearchOption func(qs url.Values)

// WithParameter filters the model catalog by a request parameter name
// (for example "tools" or "dimensions"). It is sent as ?parameter= on
// GET /v1/models/search. An empty name adds nothing.
func WithParameter(name string) ModelSearchOption {
	return func(qs url.Values) {
		if name != "" {
			qs.Set("parameter", name)
		}
	}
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
//
// Pass options such as WithParameter to add filters that are not part of
// ModelSearchParams. Existing calls without options are unchanged.
func (r *ModelsResource) Search(ctx context.Context, params ModelSearchParams, opts ...ModelSearchOption) (*ModelsPage, error) {
	var page ModelsPage
	if err := r.http.get(ctx, "/v1/models/search", modelSearchQuery(params, opts...), &page); err != nil {
		return nil, err
	}
	return &page, nil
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

// Parameters returns the request parameters documented for a model, from
// GET /v1/models/{model_id}/parameters.
//
// The body is returned undecoded so callers can unmarshal it into their own
// type. The modelID follows the same encoding rules as Get.
func (r *ModelsResource) Parameters(ctx context.Context, modelID string) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := r.http.get(ctx, modelParametersPath(modelID), nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// modelSearchQuery builds the query string for GET /v1/models/search.
func modelSearchQuery(params ModelSearchParams, opts ...ModelSearchOption) url.Values {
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
	for _, opt := range opts {
		if opt != nil {
			opt(qs)
		}
	}
	return qs
}

// escapeModelID encodes each path segment individually so that "/" in the
// model ID remains a literal slash (required for "brand/model" style IDs)
// while other reserved characters like spaces, %, ?, # are properly escaped.
func escapeModelID(modelID string) string {
	segments := strings.Split(modelID, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return strings.Join(segments, "/")
}

// modelPath returns the path for GET /v1/models/{model_id}.
func modelPath(modelID string) string {
	return "/v1/models/" + escapeModelID(modelID)
}

// modelParametersPath returns the path for GET /v1/models/{model_id}/parameters.
func modelParametersPath(modelID string) string {
	return modelPath(modelID) + "/parameters"
}
