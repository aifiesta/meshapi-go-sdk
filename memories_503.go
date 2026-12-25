package meshapi

import "net/http"

// ErrCodeVectorStoreUnavailable is the error code a memory write returns with
// HTTP 503 when the search index does not answer or a row stays locked.
//
// Nothing is changed when this error is returned, so the same call can be
// retried later. It can be returned by:
//
//	POST   /v1/memories
//	PATCH  /v1/memories/{slug_or_id}
//	DELETE /v1/memories/{slug_or_id}
//	POST   /v1/memories/{slug_or_id}/items
//	PATCH  /v1/memories/{slug_or_id}/items/{item_id}
//	DELETE /v1/memories/{slug_or_id}/items/{item_id}
//	POST   /v1/memories/{slug_or_id}/items/revive-expired
const ErrCodeVectorStoreUnavailable = "vector_store_unavailable"

// IsMemoryWriteRetryable reports whether a memory write failed with a 503
// that left the memory unchanged and can be retried later.
//
// Pass the HTTP status and error code from the returned MeshAPIError. A 503
// with no code is treated as retryable as well.
func IsMemoryWriteRetryable(status int, code string) bool {
	if status != http.StatusServiceUnavailable {
		return false
	}
	return code == "" || code == ErrCodeVectorStoreUnavailable
}
