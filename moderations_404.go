package meshapi

import (
	"errors"
	"net/http"
)

// ModerationsPath is the path of the moderations endpoint.
const ModerationsPath = "/v1/moderations"

// IsModerationsNotFound reports whether err is a 404 Not Found returned by
// POST /v1/moderations.
//
// Starting with API version v1.0.441, POST /v1/moderations documents a 404
// response. Use this helper to handle that status separately from other API
// errors. It unwraps err, so errors wrapped with fmt.Errorf("...: %w", err)
// are also detected.
//
// It returns false for a nil error, for errors that are not a *MeshAPIError,
// and for any status other than 404.
func IsModerationsNotFound(err error) bool {
	if err == nil {
		return false
	}
	var apiErr *MeshAPIError
	if !errors.As(err, &apiErr) || apiErr == nil {
		return false
	}
	return apiErr.StatusCode == http.StatusNotFound
}
