package meshapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestModelPath(t *testing.T) {
	tests := []struct {
		name    string
		modelID string
		want    string
	}{
		{"brand/model keeps slash", "openai/gpt-4o-mini", "/v1/models/openai/gpt-4o-mini"},
		{"single segment", "auto", "/v1/models/auto"},
		{"space escaped", "openai/gpt 4o", "/v1/models/openai/gpt%204o"},
		{"question mark escaped", "openai/a?b", "/v1/models/openai/a%3Fb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelPath(tt.modelID); got != tt.want {
				t.Fatalf("modelPath(%q) = %q, want %q", tt.modelID, got, tt.want)
			}
			if got := modelPath(tt.modelID) + "/parameters"; got != tt.want+"/parameters" {
				t.Fatalf("parameters path = %q", got)
			}
		})
	}
}

func TestModelSearchQueryParameter(t *testing.T) {
	q := "claude"
	limit := 10
	tests := []struct {
		name       string
		params     ModelSearchParams
		parameters []string
		want       map[string][]string
	}{
		{"no filters", ModelSearchParams{}, nil, map[string][]string{}},
		{"one parameter", ModelSearchParams{}, []string{"tools"}, map[string][]string{"parameter": {"tools"}}},
		{"repeated parameter", ModelSearchParams{}, []string{"tools", "seed"}, map[string][]string{"parameter": {"tools", "seed"}}},
		{"empty names skipped", ModelSearchParams{}, []string{"", "seed"}, map[string][]string{"parameter": {"seed"}}},
		{"combined with other filters", ModelSearchParams{Q: &q, Limit: &limit}, []string{"tools"}, map[string][]string{"q": {"claude"}, "limit": {"10"}, "parameter": {"tools"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := map[string][]string(modelSearchQuery(tt.params, tt.parameters))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("query = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestModelParametersDecode(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		wantPublished bool
		wantSupport   []string
		wantProviders [][]string
	}{
		{
			name:          "all and unknown",
			body:          `{"model_id":"openai/gpt-4o-mini","published":true,"parameters":[{"name":"temperature","support":"all","providers":["openai"],"defaults":{"/v1/chat/completions":1}},{"name":"seed","support":"unknown"}]}`,
			wantPublished: true,
			wantSupport:   []string{ParameterSupportAll, ParameterSupportUnknown},
			wantProviders: [][]string{{"openai"}, nil},
		},
		{
			name:          "unpublished empty",
			body:          `{"published":false,"parameters":[]}`,
			wantPublished: false,
			wantSupport:   []string{},
			wantProviders: [][]string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out ModelParameters
			if err := json.Unmarshal([]byte(tt.body), &out); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if out.Published != tt.wantPublished {
				t.Fatalf("published = %v, want %v", out.Published, tt.wantPublished)
			}
			if len(out.Parameters) != len(tt.wantSupport) {
				t.Fatalf("got %d parameters, want %d", len(out.Parameters), len(tt.wantSupport))
			}
			for i, p := range out.Parameters {
				if p.Support != tt.wantSupport[i] {
					t.Errorf("parameters[%d].Support = %q, want %q", i, p.Support, tt.wantSupport[i])
				}
				if !reflect.DeepEqual(p.Providers, tt.wantProviders[i]) {
					t.Errorf("parameters[%d].Providers = %v, want %v", i, p.Providers, tt.wantProviders[i])
				}
			}
		})
	}
}
