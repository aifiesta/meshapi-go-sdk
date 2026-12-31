package meshapi

import (
	"encoding/json"
	"fmt"
)

// This file covers two changes in API version v1.0.528.
//
// Rerank: the RerankResponse, RerankResult, RerankSpan and RerankUsage
// schemas are removed from the public contract, and POST /v1/rerank no
// longer documents a 404 response. The SDK ships no rerank types or
// methods, so nothing in the client depends on those schemas. Do not build
// on them.
//
// Error details: the error object of an API error can now carry
// `param_reason` and `accepted_values` beside `param`. Both fields are
// optional and additive. ErrorParamDetail and ParseErrorParamDetail read
// them from a raw error body.

// ErrorParamDetail is the parameter-related part of an API error object.
//
// A 422 that rejects a request parameter names it in Param, gives a
// machine-readable reason in ParamReason and, when the parameter takes one
// of a closed set of values, lists them in AcceptedValues. Every field is
// optional; a field the server omits keeps its zero value.
type ErrorParamDetail struct {
	// Code is the error code, for example "invalid_request_error".
	Code string `json:"code,omitempty"`
	// Message is the human-readable error message.
	Message string `json:"message,omitempty"`
	// Param names the rejected request parameter.
	Param string `json:"param,omitempty"`
	// ParamReason is a short reason code for why Param was rejected.
	ParamReason string `json:"param_reason,omitempty"`
	// AcceptedValues lists the values Param accepts, when it takes a closed
	// set. Values keep their JSON type: strings decode as string, booleans as
	// bool and numbers as float64.
	AcceptedValues []any `json:"accepted_values,omitempty"`
}

// HasAcceptedValues reports whether the error lists accepted values for the
// rejected parameter.
func (d *ErrorParamDetail) HasAcceptedValues() bool {
	return d != nil && len(d.AcceptedValues) > 0
}

// Accepts reports whether v is one of the listed accepted values. It returns
// false when the error lists no accepted values.
func (d *ErrorParamDetail) Accepts(v any) bool {
	if d == nil {
		return false
	}
	for _, a := range d.AcceptedValues {
		if a == v {
			return true
		}
	}
	return false
}

// ParseErrorParamDetail decodes the `error` object of an API error body.
//
// It returns an error when the body is not valid JSON or has no `error`
// object.
func ParseErrorParamDetail(body []byte) (*ErrorParamDetail, error) {
	var envelope struct {
		Error *ErrorParamDetail `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("meshapi: decode error body: %w", err)
	}
	if envelope.Error == nil {
		return nil, fmt.Errorf("meshapi: error body has no error object")
	}
	return envelope.Error, nil
}
