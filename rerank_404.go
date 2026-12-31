package meshapi

import "errors"

// rerankPath is the path of the rerank operation that the public API no
// longer documents as of spec v1.0.502.
const rerankPath = "/v1/rerank"

// ErrRerankRemoved reports that the rerank surface is gone from the public API.
//
// As of spec v1.0.502 the RerankResponse, RerankResult, RerankSpan and
// RerankUsage schemas are removed. The documented 404 response for
// POST /v1/rerank is also removed. Code that decoded rerank responses must
// stop depending on those shapes.
var ErrRerankRemoved = errors.New("meshapi: POST " + rerankPath + " is removed from the public API (RerankResponse, RerankResult, RerankSpan and RerankUsage no longer exist)")

// IsRerankRemoved reports whether err is ErrRerankRemoved or wraps it.
//
// It returns false for a nil error.
func IsRerankRemoved(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, ErrRerankRemoved)
}
