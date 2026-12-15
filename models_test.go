package meshapi

import (
	"testing"
)

func TestModelPaths(t *testing.T) {
	tests := []struct {
		name       string
		modelID    string
		wantDetail string
		wantParams string
	}{
		{
			name:       "brand and model keep the slash",
			modelID:    "openai/gpt-4o-mini",
			wantDetail: "/v1/models/openai/gpt-4o-mini",
			wantParams: "/v1/models/openai/gpt-4o-mini/parameters",
		},
		{
			name:       "dots are left as is",
			modelID:    "anthropic/claude-haiku-4.5",
			wantDetail: "/v1/models/anthropic/claude-haiku-4.5",
			wantParams: "/v1/models/anthropic/claude-haiku-4.5/parameters",
		},
		{
			name:       "reserved characters are escaped per segment",
			modelID:    "brand/model name?#",
			wantDetail: "/v1/models/brand/model%20name%3F%23",
			wantParams: "/v1/models/brand/model%20name%3F%23/parameters",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelPath(tt.modelID); got != tt.wantDetail {
				t.Errorf("modelPath(%q) = %q, want %q", tt.modelID, got, tt.wantDetail)
			}
			if got := modelParametersPath(tt.modelID); got != tt.wantParams {
				t.Errorf("modelParametersPath(%q) = %q, want %q", tt.modelID, got, tt.wantParams)
			}
		})
	}
}

func TestModelSearchQuery(t *testing.T) {
	q := "embed"
	free := true
	limit := 10
	tests := []struct {
		name   string
		params ModelSearchParams
		opts   []ModelSearchOption
		want   map[string]string
		absent []string
	}{
		{
			name:   "no options sends no parameter",
			params: ModelSearchParams{Q: &q},
			want:   map[string]string{"q": "embed"},
			absent: []string{"parameter"},
		},
		{
			name:   "WithParameter sets ?parameter",
			params: ModelSearchParams{Free: &free, Limit: &limit},
			opts:   []ModelSearchOption{WithParameter("dimensions")},
			want:   map[string]string{"free": "true", "limit": "10", "parameter": "dimensions"},
		},
		{
			name:   "empty parameter name is ignored",
			params: ModelSearchParams{},
			opts:   []ModelSearchOption{WithParameter("")},
			absent: []string{"parameter"},
		},
		{
			name:   "nil option is skipped",
			params: ModelSearchParams{},
			opts:   []ModelSearchOption{nil, WithParameter("tools")},
			want:   map[string]string{"parameter": "tools"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qs := modelSearchQuery(tt.params, tt.opts...)
			for k, v := range tt.want {
				if got := qs.Get(k); got != v {
					t.Errorf("query %q = %q, want %q", k, got, v)
				}
			}
			for _, k := range tt.absent {
				if qs.Has(k) {
					t.Errorf("query %q present, want absent", k)
				}
			}
		})
	}
}
