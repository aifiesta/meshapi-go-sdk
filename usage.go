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

// ListRequestPolls lists the polls recorded against a submitted job (a video
// task, batch or background response) via
// GET /v1/usage/requests/{request_id}/polls.
//
// requestID is the submit's request id. The response body is returned as raw
// JSON.
func (r *UsageResource) ListRequestPolls(ctx context.Context, requestID string) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := r.http.get(ctx, usageRequestPollsPath(requestID), nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// usageRequestPollsPath builds /v1/usage/requests/{request_id}/polls.
func usageRequestPollsPath(requestID string) string {
	return "/v1/usage/requests/" + url.PathEscape(requestID) + "/polls"
}
