package meshapi

import "errors"

// RerankRemovedPath is the path of the rerank operation that is no longer
// part of the MeshAPI public API as of spec version v1.0.500.
//
// The RerankResponse, RerankResult, RerankSpan and RerankUsage schemas were
// removed together with the operation, so the SDK no longer exposes any
// rerank types or methods.
const RerankRemovedPath = "/v1/rerank"

// ErrRerankRemoved is returned when code tries to use the removed
// POST /v1/rerank operation.
//
// Callers that previously reranked documents through MeshAPI must remove
// those calls. The API no longer documents any response, including 404,
// for this path.
var ErrRerankRemoved = errors.New("meshapi: POST /v1/rerank has been removed from the API")

// IsRerankRemoved reports whether err is, or wraps, ErrRerankRemoved.
func IsRerankRemoved(err error) bool {
	return errors.Is(err, ErrRerankRemoved)
}
