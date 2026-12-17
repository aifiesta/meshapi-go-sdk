package meshapi

// Rerank
//
// As of API v1.0.486 the rerank response schemas (RerankResponse,
// RerankResult, RerankSpan and RerankUsage) are removed from the public
// contract, and POST /v1/rerank no longer documents a 404 response.
//
// This SDK does not expose a typed rerank method or rerank response types.
// Code that decoded rerank responses into its own structs modelled on the
// removed schemas should stop relying on that shape.

// rerankPath is the gateway path whose typed response shapes were removed.
// It is kept so contract tests can assert the SDK exposes no surface for it.
const rerankPath = "/v1/rerank"
