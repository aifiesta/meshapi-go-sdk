package meshapi

// Rerank removal
//
// As of API spec v1.0.533 the rerank schemas (RerankResponse, RerankResult,
// RerankSpan and RerankUsage) are removed from the public API, and
// POST /v1/rerank no longer documents a 404 response.
//
// This SDK does not expose a rerank resource, a rerank method on Client, or
// any rerank request or response types. Code that called /v1/rerank through
// a hand-written request must be removed, because the response shape it
// decoded is no longer part of the API contract.

// removedRerankPath is the API path whose schemas were removed in v1.0.533.
// It is kept only so tests can assert that the SDK exposes no surface for it.
const removedRerankPath = "/v1/rerank"
