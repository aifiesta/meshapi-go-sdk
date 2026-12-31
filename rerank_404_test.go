package meshapi

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseErrorParamDetail(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		want       *ErrorParamDetail
		wantErr    error
		wantAnyErr bool
		wantValues bool
	}{
		{
			name: "param reason and string accepted values",
			body: `{"error":{"code":"invalid_request_error","message":"bad ratio","param":"ratio","param_reason":"unsupported_value","accepted_values":["16:9","9:16"]}}`,
			want: &ErrorParamDetail{
				Code:           "invalid_request_error",
				Message:        "bad ratio",
				Param:          "ratio",
				ParamReason:    "unsupported_value",
				AcceptedValues: []any{"16:9", "9:16"},
			},
			wantValues: true,
		},
		{
			name: "boolean accepted values keep their type",
			body: `{"error":{"param":"generate_audio","param_reason":"unsupported_value","accepted_values":[false]}}`,
			want: &ErrorParamDetail{
				Param:          "generate_audio",
				ParamReason:    "unsupported_value",
				AcceptedValues: []any{false},
			},
			wantValues: true,
		},
		{
			name: "optional fields absent",
			body: `{"error":{"code":"not_found","message":"missing"}}`,
			want: &ErrorParamDetail{Code: "not_found", Message: "missing"},
		},
		{
			name:    "no error object",
			body:    `{"object":"list"}`,
			wantErr: ErrNoErrorEnvelope,
		},
		{
			name:       "invalid json",
			body:       `{"error":`,
			wantAnyErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseErrorParamDetail([]byte(tc.body))
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if tc.wantAnyErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			if got.HasAcceptedValues() != tc.wantValues {
				t.Fatalf("HasAcceptedValues() = %v, want %v", got.HasAcceptedValues(), tc.wantValues)
			}
		})
	}
}

func TestErrorParamDetail_HasAcceptedValues_Nil(t *testing.T) {
	var d *ErrorParamDetail
	if d.HasAcceptedValues() {
		t.Fatal("nil detail must report no accepted values")
	}
}
