package meshapi

import (
	"context"
	"encoding/json"
	"net/url"
)

// UsageResource provides access to the /v1/usage endpoints.
type UsageResource struct {
	http *httpClient
}

// ListRequestPolls lists the polls recorded against a submitted job request
// (video task, batch or background response), from
// GET /v1/usage/requests/{request_id}/polls. The body is returned as raw JSON.
func (r *UsageResource) ListRequestPolls(ctx context.Context, requestID string) (json.RawMessage, error) {
	var out json.RawMessage
	if err := r.http.get(ctx, requestPollsPath(requestID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// requestPollsPath returns /v1/usage/requests/{requestID}/polls with the
// request id escaped as a single path segment.
func requestPollsPath(requestID string) string {
	return "/v1/usage/requests/" + url.PathEscape(requestID) + "/polls"
}
