package meshapi

import (
	"errors"
	"strings"
)

// RerankSpecVersion is the API spec version that removes the rerank surface.
//
// As of this version the `RerankResponse`, `RerankResult`, `RerankSpan` and
// `RerankUsage` schemas are gone from the public contract, and
// `POST /v1/rerank` no longer documents a 404 response. The SDK exposes no
// rerank method or rerank types.
const RerankSpecVersion = "v1.0.507"

// ErrRerankRemoved is returned by CheckEndpoint for the removed
// `POST /v1/rerank` operation.
var ErrRerankRemoved = errors.New("meshapi: POST /v1/rerank is removed from the public API as of " + RerankSpecVersion + "; the rerank request and response types are no longer available")

// removedEndpoint describes an operation that the SDK no longer supports.
type removedEndpoint struct {
	method string
	path   string
	err    error
}

var removedEndpoints = []removedEndpoint{
	{method: "POST", path: "/v1/rerank", err: ErrRerankRemoved},
}

// CheckEndpoint reports whether the given method and path name an operation
// removed from the public API. It returns nil for supported operations and a
// descriptive error for removed ones.
//
// Method matching is case-insensitive. A trailing slash and any query string
// on path are ignored.
func CheckEndpoint(method, path string) error {
	m := strings.ToUpper(strings.TrimSpace(method))
	p := strings.TrimSpace(path)
	if i := strings.IndexByte(p, '?'); i >= 0 {
		p = p[:i]
	}
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
	}
	for _, e := range removedEndpoints {
		if e.method == m && e.path == p {
			return e.err
		}
	}
	return nil
}
