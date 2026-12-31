package meshapi

// Rerank removal (spec v1.0.487)
//
// The public API contract no longer describes POST /v1/rerank. The
// RerankResponse, RerankResult, RerankSpan and RerankUsage schemas are removed,
// and so is the documented 404 response for that operation.
//
// This SDK does not expose a rerank resource. Do not add one: there is no
// published request or response shape to build it from. Callers that
// previously reranked documents through this endpoint should stop calling it.
// The contract describes no replacement.

// removedRerankPath is the operation path removed from the public contract.
const removedRerankPath = "/v1/rerank"

// removedRerankSchemas lists the schema names removed from the public
// contract. No exported SDK type may use these names.
var removedRerankSchemas = []string{
	"RerankResponse",
	"RerankResult",
	"RerankSpan",
	"RerankUsage",
}

// removedRerankClientMembers lists Client field and method names that would
// expose the removed operation. The Client must not define any of them.
var removedRerankClientMembers = []string{
	"Rerank",
	"Reranks",
	"Reranker",
}
