package meshapi

import "context"

// ---------------------------------------------------------------------------
// MCP registry types
// ---------------------------------------------------------------------------

// ApprovedMCPServer is one MCP server or connector that the calling key may name.
// The entry gives the label and, when the organization limits it, the tools the
// key may use. No server URL is returned.
type ApprovedMCPServer struct {
	// Label is the name a request uses to refer to the server or connector.
	Label string `json:"label"`
	// Tools lists the tools the key may call on this server. An empty list means
	// no tool list is set for the server.
	Tools []string `json:"tools,omitempty"`
}

// ApprovedMCPServerList is the response of GET /v1/mcp-registry/approved.
type ApprovedMCPServerList struct {
	Object string              `json:"object,omitempty"`
	Data   []ApprovedMCPServer `json:"data"`
}

// Labels returns the labels of every approved server, in response order.
func (l *ApprovedMCPServerList) Labels() []string {
	if l == nil {
		return nil
	}
	out := make([]string, 0, len(l.Data))
	for _, s := range l.Data {
		out = append(out, s.Label)
	}
	return out
}

// ---------------------------------------------------------------------------
// MCP registry resource
// ---------------------------------------------------------------------------

// MCPRegistryResource reads the MCP servers and connectors an organization has
// approved for use by its keys.
type MCPRegistryResource struct {
	http *httpClient
}

// MCPRegistry returns the MCP registry resource for this client.
func (c *Client) MCPRegistry() *MCPRegistryResource {
	return &MCPRegistryResource{http: c.http}
}

// ListApproved returns the MCP server labels and tools the calling key may use.
//
// A request that names an MCP server or connector not in this list is refused
// with a 403 and the error code mcp_server_not_approved.
//
// GET /v1/mcp-registry/approved
func (r *MCPRegistryResource) ListApproved(ctx context.Context) (*ApprovedMCPServerList, error) {
	var out ApprovedMCPServerList
	if err := r.http.get(ctx, "/v1/mcp-registry/approved", &out); err != nil {
		return nil, err
	}
	return &out, nil
}
