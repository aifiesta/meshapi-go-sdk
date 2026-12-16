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

// ModelParameters is the parameter listing for one model, as returned by
// GET /v1/models/{model_id}/parameters.
//
// Each parameter entry may carry provider_defaults: for each supporting
// provider, the value it applies when a request omits the parameter, with
// its source ("doc", "admin" or "probe") and source_url.
type ModelParameters map[string]any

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
	return r.search(ctx, modelSearchQuery(params, ""))
}

// SearchByParameter is Search filtered to models that accept the named
// request parameter (sent as ?parameter=). An empty parameter behaves like
// Search.
func (r *ModelsResource) SearchByParameter(ctx context.Context, parameter string, params ModelSearchParams) (*ModelsPage, error) {
	return r.search(ctx, modelSearchQuery(params, parameter))
}

func (r *ModelsResource) search(ctx context.Context, qs url.Values) (*ModelsPage, error) {
	var page ModelsPage
	if err := r.http.get(ctx, "/v1/models/search", qs, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// modelSearchQuery builds the /v1/models/search query string.
func modelSearchQuery(params ModelSearchParams, parameter string) url.Values {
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
	if parameter != "" {
		qs.Set("parameter", parameter)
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

// Parameters returns the request parameters a model accepts, including each
// parameter's provider_defaults, from GET /v1/models/{model_id}/parameters.
func (r *ModelsResource) Parameters(ctx context.Context, modelID string) (ModelParameters, error) {
	var p ModelParameters
	if err := r.http.get(ctx, modelPath(modelID)+"/parameters", nil, &p); err != nil {
		return nil, err
	}
	return p, nil
}

// modelPath encodes each path segment individually so that "/" in the model
// ID remains a literal slash (required for "brand/model" style IDs) while
// other reserved characters like spaces, %, ?, # are properly escaped.
func modelPath(modelID string) string {
	segments := strings.Split(modelID, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return "/v1/models/" + strings.Join(segments, "/")
}
