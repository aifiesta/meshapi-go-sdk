package meshapi

import "context"

// ---------------------------------------------------------------------------
// MCP registry types
// ---------------------------------------------------------------------------

// ApprovedMCPServer is one MCP server or connector that the calling key may
// name in a request. It carries the label and, when the organization limited
// it, the tools the key may use. No server URL is returned.
type ApprovedMCPServer struct {
	// Label is the name the key uses to refer to the server or connector.
	Label string `json:"label"`
	// Tools lists the tools the key may call on this server. An empty list
	// means the organization set no tool limit.
	Tools []string `json:"tools,omitempty"`
}

// ApprovedMCPServerList is the response of GET /v1/mcp-registry/approved.
type ApprovedMCPServerList struct {
	Object string              `json:"object,omitempty"`
	Data   []ApprovedMCPServer `json:"data"`
}

// Labels returns the labels of every approved server in the list.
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

// MCPRegistryResource groups the /v1/mcp-registry endpoints.
type MCPRegistryResource struct {
	http *httpClient
}

// ListApproved returns the MCP servers and connectors the calling key may use,
// with their labels and allowed tools.
//
// A request that names a server outside this list is refused with a 403
// mcp_server_not_approved error.
//
//	GET /v1/mcp-registry/approved
func (r *MCPRegistryResource) ListApproved(ctx context.Context) (*ApprovedMCPServerList, error) {
	var out ApprovedMCPServerList
	if err := r.http.get(ctx, "/v1/mcp-registry/approved", &out); err != nil {
		return nil, err
	}
	return &out, nil
}
