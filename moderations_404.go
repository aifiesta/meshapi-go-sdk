package meshapi

import (
	"errors"
	"net/http"
	"reflect"
)

// ModerationsNotFoundStatus is the HTTP status that POST /v1/moderations can
// return as of API v1.0.442.
const ModerationsNotFoundStatus = http.StatusNotFound

// IsModerationsNotFound reports whether err is a *MeshAPIError returned by
// POST /v1/moderations with HTTP status 404.
//
// It unwraps err with errors.As, so wrapped errors are matched too. It returns
// false for nil errors, non-API errors and API errors with any other status.
//
//	res, err := client.Moderations.Create(ctx, req)
//	if meshapi.IsModerationsNotFound(err) {
//		// handle the 404 response
//	}
func IsModerationsNotFound(err error) bool {
	if err == nil {
		return false
	}
	var apiErr *MeshAPIError
	if !errors.As(err, &apiErr) || apiErr == nil {
		return false
	}
	code, ok := statusCodeOf(apiErr)
	return ok && code == ModerationsNotFoundStatus
}

// statusCodeFieldNames lists the struct field names checked, in order, for an
// HTTP status code.
var statusCodeFieldNames = []string{"StatusCode", "Status", "HTTPStatus"}

// statusCodeOf reads an integer HTTP status code from a struct or pointer to a
// struct. It returns false when no integer status field is present.
func statusCodeOf(v any) (int, bool) {
	if v == nil {
		return 0, false
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return 0, false
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return 0, false
	}
	for _, name := range statusCodeFieldNames {
		f := rv.FieldByName(name)
		if !f.IsValid() {
			continue
		}
		switch f.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return int(f.Int()), true
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return int(f.Uint()), true
		}
	}
	return 0, false
}
