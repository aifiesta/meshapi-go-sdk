package meshapi

import (
	"errors"
	"net/http"
)

// RerankRemovedInSpecVersion is the API spec version in which the
// POST /v1/rerank operation and its RerankResponse, RerankResult,
// RerankSpan and RerankUsage schemas were removed.
const RerankRemovedInSpecVersion = "v1.0.496"

// RerankPath is the path of the removed rerank operation.
const RerankPath = "/v1/rerank"

// ErrRerankRemoved is returned when a call reaches the removed
// POST /v1/rerank operation. The API no longer offers reranking, and the
// SDK no longer exposes rerank request or response types.
//
// Callers that used reranking should remove those calls. Use
// errors.Is(err, ErrRerankRemoved) to detect this case.
var ErrRerankRemoved = errors.New("meshapi: POST /v1/rerank has been removed from the API as of " + RerankRemovedInSpecVersion)

// RerankStatusError maps an HTTP status code returned for POST /v1/rerank
// to an SDK error.
//
// A 404 means the operation has been removed and yields ErrRerankRemoved.
// Any other status returns nil, leaving error handling to the caller's
// usual transport path.
func RerankStatusError(status int) error {
	if status == http.StatusNotFound {
		return ErrRerankRemoved
	}
	return nil
}

// IsRerankPath reports whether path names the removed rerank operation.
func IsRerankPath(path string) bool {
	return path == RerankPath
}
