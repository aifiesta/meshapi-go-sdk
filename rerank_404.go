package meshapi

import "errors"

// ErrRerankRemoved reports that the typed rerank surface is no longer part of
// the public API.
//
// As of API v1.0.493 the RerankResponse, RerankResult, RerankSpan and
// RerankUsage schemas are removed from the public specification, and
// POST /v1/rerank no longer documents a 404 response. The SDK therefore no
// longer ships typed rerank request or response values.
//
// Code that depended on those types should stop decoding rerank responses
// into SDK types. Use errors.Is(err, ErrRerankRemoved) to detect this
// condition when it is returned or wrapped by SDK helpers.
var ErrRerankRemoved = errors.New("meshapi: the rerank response types are removed from the public API")
