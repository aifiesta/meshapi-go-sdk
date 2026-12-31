package meshapi

import (
	"encoding/json"
	"errors"
)

// This file covers two changes in API spec v1.0.529.
//
// Rerank: the RerankResponse, RerankResult, RerankSpan and RerankUsage
// schemas are no longer part of the public API, and POST /v1/rerank no
// longer documents a 404 response. The SDK exposes no rerank resource or
// rerank types. Callers that decoded rerank payloads themselves should stop
// relying on those shapes.
//
// Error details: an error body can now carry `error.param_reason` and, for
// parameters with a closed set of values, `error.accepted_values`. Both are
// optional. ParseErrorParamDetail reads them from a raw error body.

// ErrorParamDetail holds the parameter information of an API error body.
//
// All fields are optional. A field the server did not send is left at its
// zero value.
type ErrorParamDetail struct {
	// Code is the machine-readable error code, for example "invalid_request_error".
	Code string `json:"code,omitempty"`
	// Message is the human-readable error message.
	Message string `json:"message,omitempty"`
	// Param names the request parameter that was rejected.
	Param string `json:"param,omitempty"`
	// ParamReason is a short machine-readable reason for the rejection.
	ParamReason string `json:"param_reason,omitempty"`
	// AcceptedValues lists the values the parameter accepts. It is set only
	// for parameters with a closed set of values. Entries keep their JSON
	// type (string, number or bool).
	AcceptedValues []any `json:"accepted_values,omitempty"`
}

// HasAcceptedValues reports whether the error lists the accepted values for
// the rejected parameter.
func (d *ErrorParamDetail) HasAcceptedValues() bool {
	return d != nil && len(d.AcceptedValues) > 0
}

// ErrNoErrorEnvelope is returned by ParseErrorParamDetail when the body has
// no `error` object.
var ErrNoErrorEnvelope = errors.New("meshapi: response body has no error object")

// ParseErrorParamDetail reads the parameter information from a raw API error
// body of the form {"error": {...}}.
//
// It returns ErrNoErrorEnvelope when the body is valid JSON without an
// `error` object, and the JSON decoding error when the body is not valid JSON.
func ParseErrorParamDetail(body []byte) (*ErrorParamDetail, error) {
	var envelope struct {
		Error *ErrorParamDetail `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, err
	}
	if envelope.Error == nil {
		return nil, ErrNoErrorEnvelope
	}
	return envelope.Error, nil
}
