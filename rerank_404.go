package meshapi

import (
	"errors"
	"fmt"
)

// RerankPath is the path of the rerank operation removed from the public
// API in spec v1.0.511.
//
// The RerankResponse, RerankResult, RerankSpan and RerankUsage schemas were
// removed along with it. The SDK has no rerank resource and no rerank types.
// Code that called POST /v1/rerank directly must stop doing so.
const RerankPath = "/v1/rerank"

// ErrRerankRemoved reports that the rerank operation is no longer part of the
// public MeshAPI surface.
//
// Use errors.Is to detect it:
//
//	if errors.Is(err, meshapi.ErrRerankRemoved) {
//		// drop the rerank step
//	}
var ErrRerankRemoved = errors.New("meshapi: POST " + RerankPath + " has been removed from the public API")

// rerankRemovedError wraps ErrRerankRemoved with the HTTP method and path that
// was attempted. It returns nil when the request does not target the removed
// rerank operation.
func rerankRemovedError(method, path string) error {
	if method != "POST" || path != RerankPath {
		return nil
	}
	return fmt.Errorf("%s %s: %w", method, path, ErrRerankRemoved)
}
