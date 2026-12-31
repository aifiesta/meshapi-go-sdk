package meshapi

import "context"

// ---------------------------------------------------------------------------
// MCP registry types
// ---------------------------------------------------------------------------

// ApprovedMCPServer is one MCP server or connector that the calling key may
// name in a request. The registry never returns a server URL.
type ApprovedMCPServer struct {
	// Label is the name the key uses to refer to the server or connector.
	Label string `json:"label"`
	// Tools lists the tools the key may call on this server. An empty or
	// missing list means no tool restriction was set by the organization.
	Tools []string `json:"tools,omitempty"`
}

// MCPRegistryApproved is the response of GET /v1/mcp-registry/approved.
type MCPRegistryApproved struct {
	// Servers holds every MCP server and connector the key may use.
	Servers []ApprovedMCPServer `json:"servers"`
}

// Labels returns the label of every approved server, in response order.
func (a *MCPRegistryApproved) Labels() []string {
	if a == nil {
		return nil
	}
	out := make([]string, 0, len(a.Servers))
	for _, s := range a.Servers {
		out = append(out, s.Label)
	}
	return out
}

// ---------------------------------------------------------------------------
// MCP registry resource
// ---------------------------------------------------------------------------

// MCPRegistryResource reads the MCP servers and connectors an organization
// has approved for its keys.
type MCPRegistryResource struct {
	http *httpClient
}

// Approved returns the labels and tools the calling key may use.
//
// It calls GET /v1/mcp-registry/approved. A request that names an MCP server
// or connector outside this list is refused with a 403
// mcp_server_not_approved error.
func (r *MCPRegistryResource) Approved(ctx context.Context) (*MCPRegistryApproved, error) {
	var out MCPRegistryApproved
	if err := r.http.get(ctx, "/v1/mcp-registry/approved", &out); err != nil {
		return nil, err
	}
	return &out, nil
}
