package meshapi

import "context"

const decisionsPath = "/v1/decisions"

// DecisionsResource provides access to the /v1/decisions endpoint.
type DecisionsResource struct {
	http *httpClient
}

// Create sends a decision request (POST /v1/decisions) and returns the
// response body as sent by the API.
func (r *DecisionsResource) Create(ctx context.Context, body map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := r.http.post(ctx, decisionsPath, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}
