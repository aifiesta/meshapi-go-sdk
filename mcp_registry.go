package meshapi

import "context"

// ---------------------------------------------------------------------------
// MCP registry: approved servers
// ---------------------------------------------------------------------------

// ApprovedMCPServer is one MCP server or connector that the calling key's
// organization has approved. The registry returns its label and, when the
// organization set one, the list of tools the key may use. No server URL is
// returned.
type ApprovedMCPServer struct {
	// Label is the name a request uses to refer to the server or connector.
	Label string `json:"label"`
	// Tools lists the tools the key may call on this server. It is empty when
	// the approval carries no tool list.
	Tools []string `json:"tools,omitempty"`
}

// MCPRegistryApprovedResponse is the body of GET /v1/mcp-registry/approved.
type MCPRegistryApprovedResponse struct {
	Data []ApprovedMCPServer `json:"data"`
}

// Labels returns the labels of every approved server, in response order.
func (r *MCPRegistryApprovedResponse) Labels() []string {
	if r == nil {
		return nil
	}
	out := make([]string, 0, len(r.Data))
	for _, s := range r.Data {
		out = append(out, s.Label)
	}
	return out
}

// Find returns the approved server with the given label, or false when the
// label is not approved for this key. A request naming an unapproved server
// is refused with 403 mcp_server_not_approved.
func (r *MCPRegistryApprovedResponse) Find(label string) (ApprovedMCPServer, bool) {
	if r == nil {
		return ApprovedMCPServer{}, false
	}
	for _, s := range r.Data {
		if s.Label == label {
			return s, true
		}
	}
	return ApprovedMCPServer{}, false
}

// MCPRegistryResource groups the /v1/mcp-registry endpoints.
type MCPRegistryResource struct {
	http *httpClient
}

// ListApproved calls GET /v1/mcp-registry/approved and returns the labels and
// tools the calling key may use.
func (r *MCPRegistryResource) ListApproved(ctx context.Context) (*MCPRegistryApprovedResponse, error) {
	var out MCPRegistryApprovedResponse
	if err := r.http.get(ctx, "/v1/mcp-registry/approved", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
