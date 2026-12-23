package meshapi

// Rerank removal (spec v1.0.509)
//
// The MeshAPI gateway no longer offers a rerank operation. `POST /v1/rerank`
// and its request and response shapes (RerankResponse, RerankResult,
// RerankSpan and RerankUsage) have been removed from the public API
// specification.
//
// This SDK does not expose a rerank resource on Client and defines no rerank
// types. Code that called the rerank endpoint directly over HTTP must stop
// doing so. No replacement endpoint is defined in the specification.

// rerankRemovedInSpecVersion records the API specification version in which
// the rerank operation and its schemas were removed.
const rerankRemovedInSpecVersion = "v1.0.509"
