package meshapi

import "testing"

func TestModelPath(t *testing.T) {
	tests := []struct {
		name    string
		modelID string
		want    string
	}{
		{"brand slash model", "openai/gpt-4o-mini", "/v1/models/openai/gpt-4o-mini"},
		{"no slash", "gpt-4o-mini", "/v1/models/gpt-4o-mini"},
		{"space escaped", "openai/my model", "/v1/models/openai/my%20model"},
		{"question mark escaped", "openai/a?b", "/v1/models/openai/a%3Fb"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := modelPath(tc.modelID); got != tc.want {
				t.Fatalf("modelPath(%q) = %q, want %q", tc.modelID, got, tc.want)
			}
			if got := modelPath(tc.modelID) + "/parameters"; got != tc.want+"/parameters" {
				t.Fatalf("parameters path = %q", got)
			}
		})
	}
}

func TestModelSearchQuery(t *testing.T) {
	q := "claude"
	limit := 10
	tests := []struct {
		name      string
		params    ModelSearchParams
		parameter string
		want      map[string]string
		absent    []string
	}{
		{
			name:   "no parameter",
			params: ModelSearchParams{Q: &q},
			want:   map[string]string{"q": "claude"},
			absent: []string{"parameter"},
		},
		{
			name:      "parameter set",
			params:    ModelSearchParams{Limit: &limit},
			parameter: "reasoning_effort",
			want:      map[string]string{"parameter": "reasoning_effort", "limit": "10"},
		},
		{
			name:      "empty parameter omitted",
			params:    ModelSearchParams{},
			parameter: "",
			absent:    []string{"parameter", "q", "limit"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			qs := modelSearchQuery(tc.params, tc.parameter)
			for k, v := range tc.want {
				if got := qs.Get(k); got != v {
					t.Errorf("%s = %q, want %q", k, got, v)
				}
			}
			for _, k := range tc.absent {
				if qs.Has(k) {
					t.Errorf("%s should be absent, got %q", k, qs.Get(k))
				}
			}
		})
	}
}
