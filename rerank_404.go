package meshapi

import "errors"

// rerankPath is the gateway path that previously served reranking.
//
// As of API v1.0.510 the rerank operation and its schemas (RerankResponse,
// RerankResult, RerankSpan and RerankUsage) are removed from the public
// specification. The SDK does not expose a rerank resource or rerank types.
const rerankPath = "/v1/rerank"

// ErrRerankRemoved reports that reranking is no longer part of the public
// MeshAPI surface.
//
// Code that used rerank results should switch to another documented
// endpoint. Compare against this value with errors.Is.
var ErrRerankRemoved = errors.New("meshapi: POST " + rerankPath + " is removed from the public API as of v1.0.510")

// IsRerankRemoved reports whether err is, or wraps, ErrRerankRemoved.
func IsRerankRemoved(err error) bool {
	return errors.Is(err, ErrRerankRemoved)
}
