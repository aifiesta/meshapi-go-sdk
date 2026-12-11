package meshapi

import (
	"context"
	"encoding/json"
)

// decisionsPath is the path of the decisions endpoint.
const decisionsPath = "/v1/decisions"

// DecisionsResource provides access to the /v1/decisions endpoint.
type DecisionsResource struct {
	http *httpClient
}

// Create sends a request to POST /v1/decisions.
//
// body is encoded as the JSON request body. The response is returned as raw
// JSON so callers can decode it into their own type.
func (r *DecisionsResource) Create(ctx context.Context, body any) (json.RawMessage, error) {
	var out json.RawMessage
	if err := r.http.post(ctx, decisionsPath, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}
