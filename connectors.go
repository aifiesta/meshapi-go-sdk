package meshapi

import (
	"context"
	"encoding/json"
	"net/url"
)

// ConnectorsResource provides access to the /v1/connectors endpoints.
type ConnectorsResource struct {
	http *httpClient
}

// ListEndUserConnections lists end-user connections for a connector toolkit,
// from GET /v1/connectors/{toolkit}/end-users/connections. The body is
// returned as raw JSON.
func (r *ConnectorsResource) ListEndUserConnections(ctx context.Context, toolkit string, query url.Values) (json.RawMessage, error) {
	var out json.RawMessage
	if err := r.http.get(ctx, endUserConnectionsPath(toolkit), query, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateEndUserConnection creates an end-user connection for a connector
// toolkit, via POST /v1/connectors/{toolkit}/end-users/connections. body is
// marshalled as the JSON request body; the response is returned as raw JSON.
func (r *ConnectorsResource) CreateEndUserConnection(ctx context.Context, toolkit string, body any) (json.RawMessage, error) {
	var out json.RawMessage
	if err := r.http.post(ctx, endUserConnectionsPath(toolkit), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteEndUserConnection deletes an end-user connection for a connector
// toolkit, via DELETE /v1/connectors/{toolkit}/end-users/connections. query is
// appended to the path as the query string.
func (r *ConnectorsResource) DeleteEndUserConnection(ctx context.Context, toolkit string, query url.Values) error {
	path := endUserConnectionsPath(toolkit)
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return r.http.delete(ctx, path, nil)
}

// endUserConnectionsPath returns /v1/connectors/{toolkit}/end-users/connections
// with the toolkit escaped as a single path segment.
func endUserConnectionsPath(toolkit string) string {
	return "/v1/connectors/" + url.PathEscape(toolkit) + "/end-users/connections"
}
