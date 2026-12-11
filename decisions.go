package meshapi

import "context"

// DecisionsResource provides access to the /v1/decisions endpoint.
type DecisionsResource struct {
	http *httpClient
}

// ---------------------------------------------------------------------------
// Decisions (POST /v1/decisions)
// ---------------------------------------------------------------------------

// DecisionRequest is the body of POST /v1/decisions.
type DecisionRequest struct {
	// Model is a decision model id from GET /v1/models.
	Model string `json:"model"`
	// State is the input the questions are evaluated against.
	State any `json:"state,omitempty"`
	// Questions are the questions to answer.
	Questions any `json:"questions,omitempty"`
}

// DecisionResponse is the response of POST /v1/decisions. Answers are keyed
// by question name. The object is returned as decoded JSON.
type DecisionResponse map[string]any

// decisionsPath is the decisions endpoint path.
const decisionsPath = "/v1/decisions"

// Create evaluates questions against a state via POST /v1/decisions.
// It requires a key with the evaluate:write scope.
func (r *DecisionsResource) Create(ctx context.Context, req DecisionRequest) (DecisionResponse, error) {
	var out DecisionResponse
	if err := r.http.post(ctx, decisionsPath, req, &out); err != nil {
		return nil, err
	}
	return out, nil
}
