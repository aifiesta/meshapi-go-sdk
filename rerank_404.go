package meshapi

import "errors"

// ErrRerankRemoved reports that the rerank surface is no longer part of the
// public API. The RerankResponse, RerankResult, RerankSpan and RerankUsage
// schemas were removed from the API specification, and POST /v1/rerank no
// longer documents a 404 response.
//
// Code that called the rerank endpoint should stop depending on those types.
var ErrRerankRemoved = errors.New("meshapi: the rerank endpoint and its response types are removed from the public API")

// IsRerankRemoved reports whether err is, or wraps, ErrRerankRemoved.
func IsRerankRemoved(err error) bool {
	return errors.Is(err, ErrRerankRemoved)
}
