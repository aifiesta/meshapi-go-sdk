package meshapi

import "errors"

// RerankPath is the path of the rerank operation that the API no longer serves.
//
// As of API v1.0.508, POST /v1/rerank and its RerankResponse, RerankResult,
// RerankSpan and RerankUsage schemas are removed from the public contract.
// The SDK exposes no rerank resource, and none should be added.
const RerankPath = "/v1/rerank"

// ErrRerankRemoved reports that the rerank operation is not part of the API.
//
// Code that previously called POST /v1/rerank must stop doing so; the API
// offers no replacement in this version.
var ErrRerankRemoved = errors.New("meshapi: POST " + RerankPath + " is removed from the API as of v1.0.508")

// IsRerankRemoved reports whether err is, or wraps, ErrRerankRemoved.
func IsRerankRemoved(err error) bool {
	return errors.Is(err, ErrRerankRemoved)
}
