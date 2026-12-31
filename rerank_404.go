package meshapi

// Rerank surface removal (spec v1.0.490).
//
// The public API spec no longer defines the RerankResponse, RerankResult,
// RerankSpan or RerankUsage schemas. It also no longer documents a 404
// response for POST /v1/rerank. These are breaking changes, so the SDK
// exposes no rerank types or methods.
//
// Migration: remove any code that builds or decodes rerank payloads with this
// SDK. Call GET /v1/models through Client.Models to see the operations and
// models currently available.

// removedRerankSchemas lists the component schemas that spec v1.0.490 removes.
// The contract tests use it to check that the bundled OpenAPI document and the
// SDK stay in step.
var removedRerankSchemas = []string{
	"RerankResponse",
	"RerankResult",
	"RerankSpan",
	"RerankUsage",
}

// rerankPath is the operation whose documented 404 response was removed in
// spec v1.0.490. It is unexported because the SDK has no rerank method.
const rerankPath = "/v1/rerank"

// specVersion is the public API spec version this SDK slice targets.
const specVersion = "v1.0.490"
