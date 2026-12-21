package meshapi

import (
	"errors"
	"net/http"
	"strings"
)

// RerankPath is the path of the rerank operation that is no longer part of
// the public API contract.
const RerankPath = "/v1/rerank"

// ErrRerankUnavailable is returned by IsRerankOperation callers that want a
// typed reason for refusing a rerank call.
//
// As of API version v1.0.498, POST /v1/rerank no longer documents a 404
// response, and the RerankResponse, RerankResult, RerankSpan and RerankUsage
// schemas are removed from the public contract. This SDK does not expose a
// rerank method or rerank types. Code that called /v1/rerank directly must
// stop depending on that endpoint and its response shape.
var ErrRerankUnavailable = errors.New("meshapi: POST /v1/rerank is not part of the public API; the rerank schemas were removed in v1.0.498")

// IsRerankOperation reports whether method and path identify the removed
// POST /v1/rerank operation. The method match is case-insensitive, and a
// trailing slash or query string on path is ignored.
func IsRerankOperation(method, path string) bool {
	if !strings.EqualFold(method, http.MethodPost) {
		return false
	}
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	path = strings.TrimRight(path, "/")
	return path == RerankPath
}

// CheckRerankOperation returns ErrRerankUnavailable when method and path
// identify the removed POST /v1/rerank operation, and nil otherwise.
func CheckRerankOperation(method, path string) error {
	if IsRerankOperation(method, path) {
		return ErrRerankUnavailable
	}
	return nil
}
