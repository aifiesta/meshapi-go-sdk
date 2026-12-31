package meshapi

import "context"

// ---------------------------------------------------------------------------
// MCP registry types
// ---------------------------------------------------------------------------

// ApprovedMCPServer is one MCP server or connector that the calling key may
// name in a request. It carries the label to use and, when the organisation
// limited it, the tools that may be called. No server URL is returned.
type ApprovedMCPServer struct {
	// Label is the name to use for the server in a request.
	Label string `json:"label"`
	// Tools lists the tools the key may call on this server. An empty list
	// means no tool restriction was set.
	Tools []string `json:"tools,omitempty"`
}

// ApprovedMCPServersResponse is the response of GET /v1/mcp-registry/approved.
type ApprovedMCPServersResponse struct {
	Data []ApprovedMCPServer `json:"data"`
}

// Labels returns the labels of every approved server, in response order.
func (r *ApprovedMCPServersResponse) Labels() []string {
	if r == nil {
		return nil
	}
	out := make([]string, 0, len(r.Data))
	for _, s := range r.Data {
		out = append(out, s.Label)
	}
	return out
}

// ---------------------------------------------------------------------------
// MCP registry resource
// ---------------------------------------------------------------------------

// MCPRegistryResource exposes the /v1/mcp-registry endpoints available to a
// data-plane key.
type MCPRegistryResource struct {
	http *httpClient
}

// Approved lists the MCP servers and connectors the calling key may name,
// with the tools it may use on each.
//
// A request that names a server outside this list is refused with a 403
// mcp_server_not_approved error.
//
// GET /v1/mcp-registry/approved
func (r *MCPRegistryResource) Approved(ctx context.Context) (*ApprovedMCPServersResponse, error) {
	var out ApprovedMCPServersResponse
	if err := r.http.get(ctx, "/v1/mcp-registry/approved", &out); err != nil {
		return nil, err
	}
	return &out, nil
}
