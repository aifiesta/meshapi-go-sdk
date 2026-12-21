package meshapi

import (
	"errors"
	"strings"
)

// rerankRemovedInSpec is the public spec version that removed the rerank
// response schemas (RerankResponse, RerankResult, RerankSpan, RerankUsage)
// and the documented 404 response for POST /v1/rerank.
const rerankRemovedInSpec = "v1.0.499"

// rerankPath is the path of the rerank operation that the public spec no
// longer documents a response shape for.
const rerankPath = "/v1/rerank"

// ErrRerankRemoved is returned when code asks the SDK for the rerank
// operation. The public API no longer documents rerank request or response
// types as of spec v1.0.499, so the SDK does not expose a Rerank resource.
//
// Callers can test for it with errors.Is:
//
//	if errors.Is(err, meshapi.ErrRerankRemoved) {
//		// rerank is not available through the public API
//	}
var ErrRerankRemoved = errors.New("meshapi: rerank is not part of the public API (removed in spec " + rerankRemovedInSpec + ")")

// isRerankPath reports whether p addresses the removed rerank operation.
// A trailing slash and any query string are ignored. Paths that only share
// the prefix, such as "/v1/reranker", do not match.
func isRerankPath(p string) bool {
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	p = strings.TrimSuffix(p, "/")
	return p == rerankPath
}

// checkRemovedOperation returns ErrRerankRemoved when method and path name
// the removed rerank operation, and nil otherwise.
func checkRemovedOperation(method, path string) error {
	if strings.EqualFold(method, "POST") && isRerankPath(path) {
		return ErrRerankRemoved
	}
	return nil
}
