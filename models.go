package meshapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ─── Models ──────────────────────────────────────────────────────────────────

// ModelsResource provides access to the model catalog endpoints under /v1/models.
type ModelsResource struct {
	http *httpClient
}

// ListModelsParams holds the optional filters for ModelsResource.List.
// Zero values are omitted from the query string.
type ListModelsParams struct {
	// Free, when set, filters on whether a model is free to use.
	Free *bool
	// Type filters on the model type (for example "text" or "image").
	Type string
	// Provider limits the listing to one provider. Each model's
	// SupportedParameters then reflects that provider's own list.
	Provider string
}

func (p *ListModelsParams) query() string {
	if p == nil {
		return ""
	}
	q := url.Values{}
	if p.Free != nil {
		q.Set("free", strconv.FormatBool(*p.Free))
	}
	if p.Type != "" {
		q.Set("type", p.Type)
	}
	if p.Provider != "" {
		q.Set("provider", p.Provider)
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

// ModelOut is one entry of the model catalog.
//
// Raw holds the full JSON object as returned by the API, so fields this SDK
// does not model explicitly remain available.
type ModelOut struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`

	// SupportedParameters lists the tracked chat parameters that every active
	// provider of the model supports.
	//
	// A nil slice means the list is not known: the API returns null while any
	// provider's list is incomplete, and for non-text models. A non-nil empty
	// slice means no tracked parameter is supported everywhere.
	SupportedParameters []string `json:"supported_parameters"`

	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a ModelOut and keeps the raw object in Raw.
func (m *ModelOut) UnmarshalJSON(data []byte) error {
	type alias ModelOut
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*m = ModelOut(a)
	m.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// SupportsParameter reports whether name is in SupportedParameters.
// known is false when the list is null, in which case supported is always false.
func (m *ModelOut) SupportsParameter(name string) (supported bool, known bool) {
	return supportsParameter(m.SupportedParameters, name)
}

// ModelProviderOut is one provider row of a model, as returned by
// GET /v1/models/{model_id}/providers.
type ModelProviderOut struct {
	Provider string `json:"provider"`

	// SupportedParameters lists the tracked chat parameters this provider
	// supports for the model. A nil slice means the list is not known.
	SupportedParameters []string `json:"supported_parameters"`

	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a ModelProviderOut and keeps the raw object in Raw.
func (p *ModelProviderOut) UnmarshalJSON(data []byte) error {
	type alias ModelProviderOut
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*p = ModelProviderOut(a)
	p.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// SupportsParameter reports whether name is in SupportedParameters.
// known is false when the list is null, in which case supported is always false.
func (p *ModelProviderOut) SupportsParameter(name string) (supported bool, known bool) {
	return supportsParameter(p.SupportedParameters, name)
}

func supportsParameter(list []string, name string) (bool, bool) {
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

// List returns the model catalog (GET /v1/models).
func (r *ModelsResource) List(ctx context.Context, params *ListModelsParams) ([]ModelOut, error) {
	var raw json.RawMessage
	if err := r.http.get(ctx, "/v1/models"+params.query(), &raw); err != nil {
		return nil, err
	}
	var out []ModelOut
	if err := decodeList(raw, &out); err != nil {
		return nil, fmt.Errorf("meshapi: decode models: %w", err)
	}
	return out, nil
}

// Retrieve returns a single model (GET /v1/models/{model_id}).
func (r *ModelsResource) Retrieve(ctx context.Context, modelID string) (*ModelOut, error) {
	if modelID == "" {
		return nil, fmt.Errorf("meshapi: modelID is required")
	}
	var out ModelOut
	if err := r.http.get(ctx, "/v1/models/"+escapeModelID(modelID), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListProviders returns every active provider row of a model
// (GET /v1/models/{model_id}/providers), each with its own SupportedParameters.
func (r *ModelsResource) ListProviders(ctx context.Context, modelID string) ([]ModelProviderOut, error) {
	if modelID == "" {
		return nil, fmt.Errorf("meshapi: modelID is required")
	}
	var raw json.RawMessage
	if err := r.http.get(ctx, "/v1/models/"+escapeModelID(modelID)+"/providers", &raw); err != nil {
		return nil, err
	}
	var out []ModelProviderOut
	if err := decodeList(raw, &out); err != nil {
		return nil, fmt.Errorf("meshapi: decode model providers: %w", err)
	}
	return out, nil
}

// decodeList accepts either a bare JSON array or an object with a "data" array.
func decodeList(raw json.RawMessage, dst interface{}) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '[' {
		return json.Unmarshal(trimmed, dst)
	}
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(trimmed, &env); err != nil {
		return err
	}
	if len(env.Data) == 0 {
		return nil
	}
	return json.Unmarshal(env.Data, dst)
}

// escapeModelID escapes each path segment of a model id such as
// "provider/model" while keeping the separating slashes.
func escapeModelID(id string) string {
	parts := strings.Split(id, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

// ─── Parameter errors ────────────────────────────────────────────────────────

// ParameterError reasons.
const (
	ParameterReasonNotSupported      = "parameter_not_supported"
	ParameterReasonValueNotSupported = "value_not_supported"
)

// ParameterError action types.
const (
	ParameterActionRemoveParameter = "remove_parameter"
)

// ParameterError is the optional parameter_error block of an error body.
// It is present when a provider rejected a request because of a parameter the
// request sent, and names that parameter in the caller's own spelling.
type ParameterError struct {
	// Parameter is the request parameter the provider rejected.
	Parameter string `json:"parameter"`
	// Reason is ParameterReasonNotSupported or ParameterReasonValueNotSupported.
	Reason string `json:"reason"`
	// DecidedBy names who rejected the parameter (for example "provider").
	DecidedBy string `json:"decided_by,omitempty"`
	// Confidence describes how the cause was determined (for example "inferred").
	Confidence string `json:"confidence,omitempty"`
	// Action is the suggested fix.
	Action *ParameterErrorAction `json:"action,omitempty"`
}

// ParameterErrorAction is the suggested fix for a ParameterError.
type ParameterErrorAction struct {
	// Type is the action kind, for example ParameterActionRemoveParameter.
	Type string `json:"type"`
}

// UnmarshalJSON accepts the action either as an object or as a bare string.
func (a *ParameterErrorAction) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		return json.Unmarshal(trimmed, &a.Type)
	}
	type alias ParameterErrorAction
	var v alias
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	*a = ParameterErrorAction(v)
	return nil
}

// ParseParameterError extracts the parameter_error block from an error
// response body of the form {"error": {..., "param": ..., "parameter_error": {...}}}.
// It returns (nil, nil) when the body carries no such block.
func ParseParameterError(body []byte) (*ParameterError, error) {
	var env struct {
		Error *struct {
			Param          string          `json:"param"`
			ParameterError *ParameterError `json:"parameter_error"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("meshapi: decode error body: %w", err)
	}
	if env.Error == nil || env.Error.ParameterError == nil {
		return nil, nil
	}
	pe := env.Error.ParameterError
	if pe.Parameter == "" {
		pe.Parameter = env.Error.Param
	}
	return pe, nil
}
