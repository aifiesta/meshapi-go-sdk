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
	return r.search(ctx, buildModelSearchQuery(params, nil))
}

// SearchByParameters works like Search and also keeps only models whose
// supported_parameters contain every name in parameters (AND semantics).
//
// Each name is sent as a repeated ?parameter= value on GET /v1/models/search.
// Names are matched case-insensitively by the server; an unknown name matches
// no models (the server answers 200 with an empty page, not 400).
func (r *ModelsResource) SearchByParameters(ctx context.Context, params ModelSearchParams, parameters ...string) (*ModelsPage, error) {
	return r.search(ctx, buildModelSearchQuery(params, parameters))
}

func (r *ModelsResource) search(ctx context.Context, qs url.Values) (*ModelsPage, error) {
	var page ModelsPage
	if err := r.http.get(ctx, "/v1/models/search", qs, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// buildModelSearchQuery encodes ModelSearchParams plus optional repeatable
// parameter filters into a query string for GET /v1/models/search.
func buildModelSearchQuery(params ModelSearchParams, parameters []string) url.Values {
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

// Parameters returns the parameter reference for a single model from
// GET /v1/models/{model_id}/parameters.
//
// The response body is returned as raw JSON so callers can decode it into
// their own types.
func (r *ModelsResource) Parameters(ctx context.Context, modelID string) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := r.http.get(ctx, modelPath(modelID)+"/parameters", nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// modelPath builds /v1/models/{model_id}. Each path segment is encoded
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
