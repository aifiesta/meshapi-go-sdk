package meshapi

import "context"

// ---------------------------------------------------------------------------
// MCP registry types
// ---------------------------------------------------------------------------

// ApprovedMCPServer is one MCP server or connector the calling key may name.
// It carries the label and the tools the key may use. No server URL is returned.
type ApprovedMCPServer struct {
	// Label is the server or connector label to use in a request.
	Label string `json:"label"`
	// Tools lists the tools the key may call on this server. An empty list
	// means no tool restriction was set for it.
	Tools []string `json:"tools,omitempty"`
}

// ApprovedMCPServersResponse is the body of GET /v1/mcp-registry/approved.
type ApprovedMCPServersResponse struct {
	Object string              `json:"object,omitempty"`
	Data   []ApprovedMCPServer `json:"data"`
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

// MCPRegistryResource groups the /v1/mcp-registry endpoints.
type MCPRegistryResource struct {
	http *httpClient
}

// Approved lists the MCP servers and connectors the calling key may name,
// with the tools it may use on each.
//
// Calls GET /v1/mcp-registry/approved. A request naming a server outside this
// list is refused with 403 mcp_server_not_approved.
func (r *MCPRegistryResource) Approved(ctx context.Context) (*ApprovedMCPServersResponse, error) {
	var out ApprovedMCPServersResponse
	if err := r.http.get(ctx, "/v1/mcp-registry/approved", &out); err != nil {
		return nil, err
	}
	return &out, nil
}
