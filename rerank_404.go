package meshapi

import "errors"

// ErrRerankRemoved reports that the typed rerank surface is no longer part of
// the public MeshAPI contract.
//
// As of API v1.0.492 the RerankResponse, RerankResult, RerankSpan and
// RerankUsage schemas are removed, and POST /v1/rerank no longer declares a
// typed 404 response. Every operation that returned or accepted those schemas
// changes shape, so the SDK does not decode rerank payloads into typed structs.
//
// Code that depended on the typed rerank results should migrate off them.
// Check errors with errors.Is(err, ErrRerankRemoved) or IsRerankRemoved(err).
var ErrRerankRemoved = errors.New("meshapi: typed rerank schemas (RerankResponse, RerankResult, RerankSpan, RerankUsage) are removed from the public API as of v1.0.492")

// IsRerankRemoved reports whether err is, or wraps, ErrRerankRemoved.
//
// A nil error returns false.
func IsRerankRemoved(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, ErrRerankRemoved)
}
