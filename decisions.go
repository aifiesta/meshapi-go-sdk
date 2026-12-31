package meshapi

import (
	"context"
	"encoding/json"
)

// decisionsPath is the endpoint for POST /v1/decisions.
const decisionsPath = "/v1/decisions"

// DecisionsResource provides access to the /v1/decisions endpoint.
type DecisionsResource struct {
	http *httpClient
}

// Create submits a decision request via POST /v1/decisions.
//
// body is encoded as the JSON request body. The response body is returned as
// raw JSON.
func (r *DecisionsResource) Create(ctx context.Context, body any) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := r.http.post(ctx, decisionsPath, body, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}
