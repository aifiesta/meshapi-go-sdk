package meshapi

// Rerank removal (spec v1.0.532)
//
// The public API spec no longer describes a rerank operation. The rerank
// response schemas (RerankResponse, RerankResult, RerankSpan, RerankUsage)
// and the documented 404 response for POST /v1/rerank are removed.
//
// This SDK does not expose a rerank resource, rerank methods or rerank
// types. Code that called POST /v1/rerank directly must stop relying on it.
// The contract test in rerank_404_test.go keeps a rerank resource from
// being added to Client by mistake.

// specVersionRerankRemoved is the spec version in which the rerank schemas
// were removed from the public API.
const specVersionRerankRemoved = "v1.0.532"

// removedRerankPath is the path whose rerank schemas and 404 response were
// removed from the public spec. The SDK sends no requests to it.
const removedRerankPath = "/v1/rerank"
