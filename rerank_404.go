package meshapi

import (
	"encoding/json"
	"errors"
)

// This file tracks the v1.0.531 API changes that affect error handling.
//
// Breaking: the rerank schemas (RerankResponse, RerankResult, RerankSpan and
// RerankUsage) and the documented 404 response of POST /v1/rerank are removed
// from the public API. The SDK exposes no rerank types or methods.
//
// Added: error details may now carry `accepted_values` and `param_reason`.
// Use ParseErrorDetailExtras to read them from an error response body.

// ErrorDetailExtras holds the optional error detail fields added in v1.0.531.
type ErrorDetailExtras struct {
	// AcceptedValues lists the values the API accepts for the rejected
	// parameter, when the API reports them.
	AcceptedValues []any `json:"accepted_values,omitempty"`
	// ParamReason explains why the parameter was rejected, when reported.
	ParamReason string `json:"param_reason,omitempty"`
}

// HasExtras reports whether any of the optional fields are set.
func (e ErrorDetailExtras) HasExtras() bool {
	return len(e.AcceptedValues) > 0 || e.ParamReason != ""
}

// ErrEmptyErrorBody is returned by ParseErrorDetailExtras for an empty body.
var ErrEmptyErrorBody = errors.New("meshapi: empty error body")

// ParseErrorDetailExtras reads `accepted_values` and `param_reason` from an
// error response body. It accepts both an `{"error": {...}}` envelope and a
// bare error detail object. Missing fields are left at their zero values.
func ParseErrorDetailExtras(body []byte) (ErrorDetailExtras, error) {
	var out ErrorDetailExtras
	if len(body) == 0 {
		return out, ErrEmptyErrorBody
	}

	var envelope struct {
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return out, err
	}

	detail := body
	if len(envelope.Error) > 0 && envelope.Error[0] == '{' {
		detail = envelope.Error
	}
	if err := json.Unmarshal(detail, &out); err != nil {
		return ErrorDetailExtras{}, err
	}
	return out, nil
}
