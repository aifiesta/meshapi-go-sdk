package meshapi

import (
	"reflect"
	"testing"
)

func TestParseErrorParamDetail(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    *ErrorParamDetail
		wantErr bool
	}{
		{
			name: "param with reason and accepted string values",
			body: `{"error":{"code":"invalid_request_error","message":"bad ratio","param":"ratio","param_reason":"unsupported_value","accepted_values":["16:9","9:16"]}}`,
			want: &ErrorParamDetail{
				Code:           "invalid_request_error",
				Message:        "bad ratio",
				Param:          "ratio",
				ParamReason:    "unsupported_value",
				AcceptedValues: []any{"16:9", "9:16"},
			},
		},
		{
			name: "accepted boolean values keep their type",
			body: `{"error":{"param":"generate_audio","param_reason":"unsupported_value","accepted_values":[false]}}`,
			want: &ErrorParamDetail{
				Param:          "generate_audio",
				ParamReason:    "unsupported_value",
				AcceptedValues: []any{false},
			},
		},
		{
			name: "param without accepted values",
			body: `{"error":{"param":"duration","param_reason":"out_of_range"}}`,
			want: &ErrorParamDetail{Param: "duration", ParamReason: "out_of_range"},
		},
		{
			name: "older error without new fields",
			body: `{"error":{"code":"not_found","message":"missing"}}`,
			want: &ErrorParamDetail{Code: "not_found", Message: "missing"},
		},
		{
			name:    "no error object",
			body:    `{"detail":"x"}`,
			wantErr: true,
		},
		{
			name:    "invalid json",
			body:    `{"error":`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseErrorParamDetail([]byte(tt.body))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestErrorParamDetailAccepts(t *testing.T) {
	d := &ErrorParamDetail{Param: "resolution", AcceptedValues: []any{"720p", "1080p"}}
	var nilDetail *ErrorParamDetail

	tests := []struct {
		name       string
		detail     *ErrorParamDetail
		value      any
		wantAccept bool
		wantHas    bool
	}{
		{name: "listed value", detail: d, value: "1080p", wantAccept: true, wantHas: true},
		{name: "unlisted value", detail: d, value: "4k", wantAccept: false, wantHas: true},
		{name: "no accepted values", detail: &ErrorParamDetail{Param: "duration"}, value: "5", wantAccept: false, wantHas: false},
		{name: "nil detail", detail: nilDetail, value: "720p", wantAccept: false, wantHas: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.detail.Accepts(tt.value); got != tt.wantAccept {
				t.Fatalf("Accepts(%v) = %v, want %v", tt.value, got, tt.wantAccept)
			}
			if got := tt.detail.HasAcceptedValues(); got != tt.wantHas {
				t.Fatalf("HasAcceptedValues() = %v, want %v", got, tt.wantHas)
			}
		})
	}
}
