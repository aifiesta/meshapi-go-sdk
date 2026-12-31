package meshapi

import (
	"encoding/json"
	"errors"
)

// ErrRerankRemoved reports that the rerank surface is no longer part of the
// MeshAPI public API.
//
// As of API v1.0.530 the `RerankResponse`, `RerankResult`, `RerankSpan` and
// `RerankUsage` schemas are removed, and `POST /v1/rerank` no longer documents
// a 404 response. The SDK exposes no rerank method. Code that called the
// endpoint directly should stop doing so.
var ErrRerankRemoved = errors.New("meshapi: the rerank endpoint and its response types are removed from the public API")

// ErrorParamDetail holds the parameter details that an error response can
// carry in its `error` object.
//
// Every field is optional. `ParamReason` and `AcceptedValues` are additive
// fields of `ErrorDetail`: a 422 that names a parameter may say why it was
// refused and, for a closed set of choices, which values are accepted.
type ErrorParamDetail struct {
	// Param names the request parameter the error is about, if any.
	Param string `json:"param,omitempty"`
	// ParamReason says why the parameter was refused, if the server stated it.
	ParamReason string `json:"param_reason,omitempty"`
	// AcceptedValues lists the values the parameter accepts, when the
	// parameter takes one of a closed set. It is empty otherwise.
	AcceptedValues []string `json:"accepted_values,omitempty"`
}

// HasAcceptedValues reports whether the error lists accepted values.
func (d *ErrorParamDetail) HasAcceptedValues() bool {
	return d != nil && len(d.AcceptedValues) > 0
}

// ParseErrorParamDetail reads the parameter details from a raw error response
// body of the form `{"error": {...}}`.
//
// It returns an empty, non-nil detail when the body has no `error` object or
// the object carries none of the parameter fields. It returns an error only
// when the body is not valid JSON.
func ParseErrorParamDetail(body []byte) (*ErrorParamDetail, error) {
	var envelope struct {
		Error *ErrorParamDetail `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, err
	}
	if envelope.Error == nil {
		return &ErrorParamDetail{}, nil
	}
	return envelope.Error, nil
}
