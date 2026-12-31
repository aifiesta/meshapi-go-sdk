package meshapi

import "context"

// ---------------------------------------------------------------------------
// MCP registry types
// ---------------------------------------------------------------------------

// ApprovedMCPServer is one MCP server or connector that the calling key may
// name in a request. The registry returns the label and the approved tools
// only; server URLs are never included.
type ApprovedMCPServer struct {
	// Label is the name the key uses to refer to the server or connector.
	Label string `json:"label"`
	// Tools lists the tools the org approved for this server. An empty or
	// missing list means the approval has no tool restriction.
	Tools []string `json:"tools,omitempty"`
}

// ApprovedMCPServersResponse is the response of GET /v1/mcp-registry/approved.
type ApprovedMCPServersResponse struct {
	Data []ApprovedMCPServer `json:"data"`
}

// Labels returns the approved labels in response order.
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

// Allows reports whether the response approves the given label and tool.
// When tool is empty, only the label is checked. A server with no tool list
// allows every tool.
func (r *ApprovedMCPServersResponse) Allows(label, tool string) bool {
	if r == nil {
		return false
	}
	for _, s := range r.Data {
		if s.Label != label {
			continue
		}
		if tool == "" || len(s.Tools) == 0 {
			return true
		}
		for _, t := range s.Tools {
			if t == tool {
				return true
			}
		}
		return false
	}
	return false
}

// ---------------------------------------------------------------------------
// MCP registry resource
// ---------------------------------------------------------------------------

// MCPRegistryResource exposes the /v1/mcp-registry endpoints available to
// data-plane keys.
type MCPRegistryResource struct {
	http *httpClient
}

// MCPRegistry returns the MCP registry resource for this client.
func (c *Client) MCPRegistry() *MCPRegistryResource {
	return &MCPRegistryResource{http: c.http}
}

// ListApproved calls GET /v1/mcp-registry/approved and returns the MCP
// server and connector labels, with their approved tools, that the calling
// key may use. Naming any other server in a request is refused with a 403
// mcp_server_not_approved error.
func (r *MCPRegistryResource) ListApproved(ctx context.Context) (*ApprovedMCPServersResponse, error) {
	var out ApprovedMCPServersResponse
	if err := r.http.get(ctx, "/v1/mcp-registry/approved", &out); err != nil {
		return nil, err
	}
	return &out, nil
}
