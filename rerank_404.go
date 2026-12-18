package meshapi

import (
	"errors"
	"net/http"
	"strings"
)

// rerankPath is the path of the rerank operation. As of API v1.0.488 the
// public contract no longer describes a request or response shape for it:
// the RerankResponse, RerankResult, RerankSpan and RerankUsage schemas are
// removed, and so is the documented 404 response for POST /v1/rerank.
const rerankPath = "/v1/rerank"

// ErrRerankRemoved is returned when code in this SDK is asked to call
// POST /v1/rerank. The SDK has no rerank types to decode a response into,
// so the call is refused locally instead of being sent.
//
// Use errors.Is(err, ErrRerankRemoved) to detect it.
var ErrRerankRemoved = errors.New("meshapi: POST /v1/rerank is not part of the public API; the rerank request and response types are removed")

// checkRemovedOperation reports whether method and path name an operation
// that the public contract no longer describes. It returns ErrRerankRemoved
// for POST /v1/rerank (with or without a trailing slash or query string) and
// nil for every other operation.
func checkRemovedOperation(method, path string) error {
	if !strings.EqualFold(method, http.MethodPost) {
		return nil
	}
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	path = strings.TrimSuffix(path, "/")
	if path == rerankPath {
		return ErrRerankRemoved
	}
	return nil
}
