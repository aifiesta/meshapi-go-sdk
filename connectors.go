package meshapi

import (
	"context"
	"net/url"
)

// ConnectorsResource provides access to the /v1/connectors end-user
// connection endpoints.
type ConnectorsResource struct {
	http *httpClient
}

// ---------------------------------------------------------------------------
// End-user connections (/v1/connectors/{toolkit}/end-users/connections)
// ---------------------------------------------------------------------------

// EndUserConnectionParams identifies the end user a connection belongs to.
type EndUserConnectionParams struct {
	// EndUserID is your identifier for the end user.
	EndUserID string `json:"end_user_id,omitempty"`
}

// EndUserConnection is a connector connection returned by the API. The
// object is returned as decoded JSON.
type EndUserConnection map[string]any

// endUserConnectionsPath returns the end-user connections path for toolkit.
func endUserConnectionsPath(toolkit string) string {
	return "/v1/connectors/" + url.PathEscape(toolkit) + "/end-users/connections"
}

// endUserConnectionsQuery encodes params as query string values.
func endUserConnectionsQuery(params EndUserConnectionParams) url.Values {
	qs := url.Values{}
	if params.EndUserID != "" {
		qs.Set("end_user_id", params.EndUserID)
	}
	return qs
}

// CreateEndUserConnection starts a connection for an end user on toolkit via
// POST /v1/connectors/{toolkit}/end-users/connections.
func (r *ConnectorsResource) CreateEndUserConnection(ctx context.Context, toolkit string, params EndUserConnectionParams) (EndUserConnection, error) {
	var out EndUserConnection
	if err := r.http.post(ctx, endUserConnectionsPath(toolkit), params, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListEndUserConnections returns the end-user connections on toolkit via
// GET /v1/connectors/{toolkit}/end-users/connections.
func (r *ConnectorsResource) ListEndUserConnections(ctx context.Context, toolkit string, params EndUserConnectionParams) (EndUserConnection, error) {
	var out EndUserConnection
	if err := r.http.get(ctx, endUserConnectionsPath(toolkit), endUserConnectionsQuery(params), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteEndUserConnection removes an end user's connection on toolkit via
// DELETE /v1/connectors/{toolkit}/end-users/connections.
func (r *ConnectorsResource) DeleteEndUserConnection(ctx context.Context, toolkit string, params EndUserConnectionParams) error {
	path := endUserConnectionsPath(toolkit)
	if qs := endUserConnectionsQuery(params); len(qs) > 0 {
		path += "?" + qs.Encode()
	}
	return r.http.delete(ctx, path, nil)
}
