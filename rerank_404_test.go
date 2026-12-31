package meshapi

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseErrorParamDetail(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    *ErrorParamDetail
		wantErr bool
		hasVals bool
	}{
		{
			name:    "all fields",
			body:    `{"error":{"message":"bad ratio","param":"aspect_ratio","param_reason":"unsupported value","accepted_values":["16:9","9:16"]}}`,
			want:    &ErrorParamDetail{Param: "aspect_ratio", ParamReason: "unsupported value", AcceptedValues: []string{"16:9", "9:16"}},
			hasVals: true,
		},
		{
			name: "param and reason only",
			body: `{"error":{"param":"duration","param_reason":"out of range"}}`,
			want: &ErrorParamDetail{Param: "duration", ParamReason: "out of range"},
		},
		{
			name: "no parameter fields",
			body: `{"error":{"message":"unauthorized"}}`,
			want: &ErrorParamDetail{},
		},
		{
			name: "no error object",
			body: `{}`,
			want: &ErrorParamDetail{},
		},
		{
			name:    "invalid json",
			body:    `not json`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseErrorParamDetail([]byte(tt.body))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			if got.HasAcceptedValues() != tt.hasVals {
				t.Fatalf("HasAcceptedValues() = %v, want %v", got.HasAcceptedValues(), tt.hasVals)
			}
		})
	}
}

func TestErrorParamDetail_HasAcceptedValues_Nil(t *testing.T) {
	var d *ErrorParamDetail
	if d.HasAcceptedValues() {
		t.Fatalf("nil detail must report no accepted values")
	}
}

func TestErrRerankRemoved(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "sentinel", err: ErrRerankRemoved, want: true},
		{name: "other error", err: errors.New("other"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, ErrRerankRemoved); got != tt.want {
				t.Fatalf("errors.Is = %v, want %v", got, tt.want)
			}
		})
	}
}
