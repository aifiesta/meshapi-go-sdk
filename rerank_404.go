package meshapi

import "errors"

// rerankPath is the path of the rerank endpoint, which is no longer part of
// the public MeshAPI API as of spec v1.0.497.
const rerankPath = "/v1/rerank"

// ErrRerankRemoved is returned by helpers that previously targeted
// POST /v1/rerank.
//
// The rerank endpoint and its RerankResponse, RerankResult, RerankSpan and
// RerankUsage schemas have been removed from the API. The SDK exposes no
// rerank method or types. Callers that relied on reranking should stop
// calling the endpoint and handle ranking in their own code.
var ErrRerankRemoved = errors.New("meshapi: POST " + rerankPath + " has been removed from the MeshAPI API")

// IsRerankRemoved reports whether err is, or wraps, ErrRerankRemoved.
//
//	if meshapi.IsRerankRemoved(err) {
//		// fall back to local ranking
//	}
func IsRerankRemoved(err error) bool {
	return errors.Is(err, ErrRerankRemoved)
}
