package meshapi

import (
	"context"
	"net/url"
)

// ConnectorsResource provides access to the
// /v1/connectors/{toolkit}/end-users/connections endpoints.
type ConnectorsResource struct {
	http *httpClient
}

// EndUserConnection is a connection between one of your end users and a
// connector toolkit. Fields are returned as sent by the API.
type EndUserConnection map[string]any

// CreateEndUserConnection creates an end-user connection for the toolkit
// (POST /v1/connectors/{toolkit}/end-users/connections).
func (r *ConnectorsResource) CreateEndUserConnection(ctx context.Context, toolkit string, body map[string]any) (EndUserConnection, error) {
	var out EndUserConnection
	if err := r.http.post(ctx, endUserConnectionsPath(toolkit), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListEndUserConnections lists end-user connections for the toolkit
// (GET /v1/connectors/{toolkit}/end-users/connections). Pass nil for no
// query filters.
func (r *ConnectorsResource) ListEndUserConnections(ctx context.Context, toolkit string, query url.Values) (map[string]any, error) {
	var out map[string]any
	if err := r.http.get(ctx, endUserConnectionsPath(toolkit), query, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteEndUserConnections removes end-user connections for the toolkit
// (DELETE /v1/connectors/{toolkit}/end-users/connections).
func (r *ConnectorsResource) DeleteEndUserConnections(ctx context.Context, toolkit string) error {
	return r.http.delete(ctx, endUserConnectionsPath(toolkit), nil)
}

func endUserConnectionsPath(toolkit string) string {
	return "/v1/connectors/" + url.PathEscape(toolkit) + "/end-users/connections"
}
