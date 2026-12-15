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

// ListEndUserConnections lists end-user connections for a connector toolkit
// via GET /v1/connectors/{toolkit}/end-users/connections.
//
// The response body is returned as raw JSON.
func (r *ConnectorsResource) ListEndUserConnections(ctx context.Context, toolkit string) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := r.http.get(ctx, connectorEndUserConnectionsPath(toolkit), nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// CreateEndUserConnection creates an end-user connection for a connector
// toolkit via POST /v1/connectors/{toolkit}/end-users/connections.
//
// body is encoded as the JSON request body. The response body is returned as
// raw JSON.
func (r *ConnectorsResource) CreateEndUserConnection(ctx context.Context, toolkit string, body any) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := r.http.post(ctx, connectorEndUserConnectionsPath(toolkit), body, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// DeleteEndUserConnections removes end-user connections for a connector
// toolkit via DELETE /v1/connectors/{toolkit}/end-users/connections.
func (r *ConnectorsResource) DeleteEndUserConnections(ctx context.Context, toolkit string) error {
	return r.http.delete(ctx, connectorEndUserConnectionsPath(toolkit), nil)
}

// connectorEndUserConnectionsPath builds the end-user connections path for a
// toolkit, escaping the toolkit as a single path segment.
func connectorEndUserConnectionsPath(toolkit string) string {
	return "/v1/connectors/" + url.PathEscape(toolkit) + "/end-users/connections"
}
