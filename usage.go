package meshapi

import (
	"context"
	"net/url"
)

// UsageResource provides access to the /v1/usage endpoints.
type UsageResource struct {
	http *httpClient
}

// RequestPolls lists the polls recorded against a job's submit request
// (GET /v1/usage/requests/{request_id}/polls). Each poll of a video task,
// batch or background response carries the submit's request id as
// parent_request_id.
func (r *UsageResource) RequestPolls(ctx context.Context, requestID string) (map[string]any, error) {
	var out map[string]any
	if err := r.http.get(ctx, requestPollsPath(requestID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func requestPollsPath(requestID string) string {
	return "/v1/usage/requests/" + url.PathEscape(requestID) + "/polls"
}
