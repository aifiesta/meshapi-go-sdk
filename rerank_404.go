package meshapi

// Rerank removal
//
// As of API version v1.0.535 the public specification no longer describes
// POST /v1/rerank. The RerankResponse, RerankResult, RerankSpan and
// RerankUsage schemas have been removed, along with the documented 404
// response for that path.
//
// The SDK therefore exposes no Rerank resource and no rerank request or
// response types. Code that called the rerank endpoint must be removed;
// there is no replacement endpoint in this API version.

// removedEndpoints lists public API paths that the SDK intentionally does not
// expose because they were removed from the public specification.
var removedEndpoints = []removedEndpoint{
	{
		Method:      "POST",
		Path:        "/v1/rerank",
		ClientField: "Rerank",
		SpecVersion: "v1.0.535",
	},
}

// removedEndpoint describes an operation that is no longer part of the public
// API surface and must not have a resource on Client.
type removedEndpoint struct {
	// Method is the HTTP method of the removed operation.
	Method string
	// Path is the request path of the removed operation.
	Path string
	// ClientField is the Client field name a resource for this operation
	// would have used.
	ClientField string
	// SpecVersion is the API version in which the operation was removed.
	SpecVersion string
}
