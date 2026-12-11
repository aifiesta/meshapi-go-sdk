package meshapi

import (
	"context"
	"encoding/json"
	"net/url"
)

// ---------------------------------------------------------------------------
// Connectors: end-user connections
// (/v1/connectors/{toolkit}/end-users/connections)
// ---------------------------------------------------------------------------

// EndUserConnectionParams scopes an end-user connection call. Each entry is
// sent as a query parameter.
type EndUserConnectionParams struct {
	// Query holds query parameters for the request, e.g. the end-user id.
	Query url.Values
}

// ConnectorsResource provides access to the /v1/connectors endpoints.
type ConnectorsResource struct {
	http *httpClient
}

// ListEndUserConnections lists the end-user connections for a toolkit
// (GET /v1/connectors/{toolkit}/end-users/connections).
//
// The response is returned as raw JSON.
func (r *ConnectorsResource) ListEndUserConnections(ctx context.Context, toolkit string, params EndUserConnectionParams) (json.RawMessage, error) {
	var out json.RawMessage
	if err := r.http.get(ctx, endUserConnectionsPath(toolkit), params.Query, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateEndUserConnection creates an end-user connection for a toolkit
// (POST /v1/connectors/{toolkit}/end-users/connections).
//
// body is encoded as the JSON request body. The response is returned as raw JSON.
func (r *ConnectorsResource) CreateEndUserConnection(ctx context.Context, toolkit string, body any) (json.RawMessage, error) {
	var out json.RawMessage
	if err := r.http.post(ctx, endUserConnectionsPath(toolkit), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteEndUserConnections deletes end-user connections for a toolkit
// (DELETE /v1/connectors/{toolkit}/end-users/connections).
//
// params.Query is appended to the path as a query string.
func (r *ConnectorsResource) DeleteEndUserConnections(ctx context.Context, toolkit string, params EndUserConnectionParams) error {
	return r.http.delete(ctx, withQuery(endUserConnectionsPath(toolkit), params.Query), nil)
}

// endUserConnectionsPath builds /v1/connectors/{toolkit}/end-users/connections
// with the toolkit escaped as a single path segment.
func endUserConnectionsPath(toolkit string) string {
	return "/v1/connectors/" + url.PathEscape(toolkit) + "/end-users/connections"
}

// withQuery appends an encoded query string to path when qs is non-empty.
func withQuery(path string, qs url.Values) string {
	if len(qs) == 0 {
		return path
	}
	return path + "?" + qs.Encode()
}
