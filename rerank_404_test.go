package meshapi

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseErrorDetailExtras(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		want      ErrorDetailExtras
		wantExtra bool
		wantErr   error
		anyErr    bool
	}{
		{
			name: "envelope with both fields",
			body: `{"error":{"message":"bad value","param":"resolution","accepted_values":["1K","2K"],"param_reason":"unsupported_value"}}`,
			want: ErrorDetailExtras{
				AcceptedValues: []any{"1K", "2K"},
				ParamReason:    "unsupported_value",
			},
			wantExtra: true,
		},
		{
			name:      "bare detail object",
			body:      `{"param_reason":"out_of_range"}`,
			want:      ErrorDetailExtras{ParamReason: "out_of_range"},
			wantExtra: true,
		},
		{
			name:      "numeric accepted values",
			body:      `{"error":{"accepted_values":[1,2]}}`,
			want:      ErrorDetailExtras{AcceptedValues: []any{float64(1), float64(2)}},
			wantExtra: true,
		},
		{
			name: "no new fields",
			body: `{"error":{"message":"Invalid or missing API key.","code":"unauthorized"}}`,
			want: ErrorDetailExtras{},
		},
		{
			name: "string error field is treated as bare body",
			body: `{"error":"oops","param_reason":"missing"}`,
			want: ErrorDetailExtras{ParamReason: "missing"},
			wantExtra: true,
		},
		{
			name:    "empty body",
			body:    ``,
			wantErr: ErrEmptyErrorBody,
		},
		{
			name:   "invalid json",
			body:   `{not json`,
			anyErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseErrorDetailExtras([]byte(tt.body))
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if tt.anyErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if got.HasExtras() != tt.wantExtra {
				t.Errorf("HasExtras() = %v, want %v", got.HasExtras(), tt.wantExtra)
			}
		})
	}
}
