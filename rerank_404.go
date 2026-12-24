package meshapi

import "errors"

// ---------------------------------------------------------------------------
// Rerank removal
// ---------------------------------------------------------------------------

// RerankPath is the path of the rerank endpoint. From API version v1.0.517
// the RerankResponse, RerankResult, RerankSpan and RerankUsage schemas are
// removed from the public spec, and the endpoint no longer documents a typed
// response. The SDK does not offer a typed rerank method.
const RerankPath = "/v1/rerank"

// ErrRerankRemoved reports that reranking is not available through the SDK.
// Wrap it or compare with errors.Is.
var ErrRerankRemoved = errors.New("meshapi: rerank is removed from the API; its response types are no longer published")

// IsRerankRemoved reports whether err is, or wraps, ErrRerankRemoved.
func IsRerankRemoved(err error) bool {
	return errors.Is(err, ErrRerankRemoved)
}
