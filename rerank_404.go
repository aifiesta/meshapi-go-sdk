package meshapi

import "errors"

// ErrRerankRemoved reports that the rerank surface is no longer part of the
// public API.
//
// The RerankResponse, RerankResult, RerankSpan and RerankUsage schemas are
// removed from the API specification, along with the documented 404 response
// of POST /v1/rerank. The SDK no longer exposes rerank types; code that used
// them must be removed.
var ErrRerankRemoved = errors.New("meshapi: rerank is removed from the API; RerankResponse, RerankResult, RerankSpan and RerankUsage are no longer available")
