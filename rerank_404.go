package meshapi

// This file records how spec v1.0.495 changes the rerank surface.
//
// In v1.0.495 the public spec no longer lists a 404 response for
// POST /v1/rerank. It also removes the RerankResponse, RerankResult,
// RerankSpan and RerankUsage schemas. Every operation that returned or
// accepted those schemas changes shape.
//
// The SDK therefore does not publish typed rerank request or response
// models for this spec version. Callers should not depend on the removed
// shapes.

// rerankOperation is the operation whose documented responses changed in
// spec v1.0.495.
const rerankOperation = "POST /v1/rerank"

// rerankRemovedStatus is the response status that is no longer documented
// for rerankOperation.
const rerankRemovedStatus = 404

// removedRerankSchemas lists the schemas removed from the public spec in
// v1.0.495.
var removedRerankSchemas = []string{
	"RerankResponse",
	"RerankResult",
	"RerankSpan",
	"RerankUsage",
}

// isRemovedRerankSchema reports whether name is one of the rerank schemas
// removed in spec v1.0.495.
func isRemovedRerankSchema(name string) bool {
	for _, s := range removedRerankSchemas {
		if s == name {
			return true
		}
	}
	return false
}
