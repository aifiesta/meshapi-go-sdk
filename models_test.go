package meshapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestModelPath_Parameters(t *testing.T) {
	tests := []struct {
		name    string
		modelID string
		suffix  string
		want    string
	}{
		{"detail", "openai/gpt-4o-mini", "", "/v1/models/openai/gpt-4o-mini"},
		{"parameters", "openai/gpt-4o-mini", "/parameters", "/v1/models/openai/gpt-4o-mini/parameters"},
		{"second brand", "anthropic/claude-haiku-4.5", "/parameters", "/v1/models/anthropic/claude-haiku-4.5/parameters"},
		{"escaped segment", "brand/a b?c", "/parameters", "/v1/models/brand/a%20b%3Fc/parameters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelPath(tt.modelID, tt.suffix); got != tt.want {
				t.Fatalf("modelPath(%q, %q) = %q, want %q", tt.modelID, tt.suffix, got, tt.want)
			}
		})
	}
}

func TestModelSearchQuery_Parameter(t *testing.T) {
	q := "gpt"
	tests := []struct {
		name       string
		params     ModelSearchParams
		parameters []string
		want       []string
		wantQ      string
	}{
		{name: "none", params: ModelSearchParams{}, parameters: nil, want: nil},
		{name: "single", params: ModelSearchParams{}, parameters: []string{"tools"}, want: []string{"tools"}},
		{name: "repeated", params: ModelSearchParams{}, parameters: []string{"tools", "seed"}, want: []string{"tools", "seed"}},
		{name: "empty names skipped", params: ModelSearchParams{}, parameters: []string{"", "seed"}, want: []string{"seed"}},
		{name: "with other filters", params: ModelSearchParams{Q: &q}, parameters: []string{"temperature"}, want: []string{"temperature"}, wantQ: "gpt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qs := modelSearchQuery(tt.params, tt.parameters)
			got := qs["parameter"]
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parameter = %v, want %v", got, tt.want)
			}
			if qs.Get("q") != tt.wantQ {
				t.Fatalf("q = %q, want %q", qs.Get("q"), tt.wantQ)
			}
		})
	}
}

func TestModelParameters_Decode(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		wantPublished bool
		wantCount     int
		wantSupport   string
		wantProviders int
	}{
		{
			name:          "supported by all",
			body:          `{"model_id":"openai/gpt-4o-mini","published":true,"parameters":[{"name":"temperature","description":"Sampling temperature","schema":{"type":"number"},"defaults":{"chat":1},"support":"all","providers":["openai"]}]}`,
			wantPublished: true,
			wantCount:     1,
			wantSupport:   ParameterSupportAll,
			wantProviders: 1,
		},
		{
			name:          "unknown names no provider",
			body:          `{"published":false,"parameters":[{"name":"seed","support":"unknown"}]}`,
			wantPublished: false,
			wantCount:     1,
			wantSupport:   ParameterSupportUnknown,
			wantProviders: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p ModelParameters
			if err := json.Unmarshal([]byte(tt.body), &p); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if p.Published != tt.wantPublished {
				t.Fatalf("published = %v, want %v", p.Published, tt.wantPublished)
			}
			if len(p.Parameters) != tt.wantCount {
				t.Fatalf("len(parameters) = %d, want %d", len(p.Parameters), tt.wantCount)
			}
			if p.Parameters[0].Support != tt.wantSupport {
				t.Fatalf("support = %q, want %q", p.Parameters[0].Support, tt.wantSupport)
			}
			if len(p.Parameters[0].Providers) != tt.wantProviders {
				t.Fatalf("providers = %v, want %d entries", p.Parameters[0].Providers, tt.wantProviders)
			}
		})
	}
}
