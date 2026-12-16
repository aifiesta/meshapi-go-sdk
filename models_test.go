package meshapi

import "testing"

func TestModelPath(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"brand slash model", "openai/gpt-4o-mini", "/v1/models/openai/gpt-4o-mini"},
		{"space escaped", "a b/c", "/v1/models/a%20b/c"},
		{"single segment", "plain", "/v1/models/plain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelPath(tt.id); got != tt.want {
				t.Fatalf("modelPath(%q) = %q, want %q", tt.id, got, tt.want)
			}
			if got := modelPath(tt.id) + "/parameters"; got != tt.want+"/parameters" {
				t.Fatalf("parameters path = %q", got)
			}
		})
	}
}

func TestModelSearchQueryParameter(t *testing.T) {
	q := "gpt"
	tests := []struct {
		name      string
		params    ModelSearchParams
		parameter string
		wantParam string
		wantQ     string
	}{
		{"no parameter", ModelSearchParams{}, "", "", ""},
		{"parameter only", ModelSearchParams{}, "temperature", "temperature", ""},
		{"parameter with q", ModelSearchParams{Q: &q}, "top_p", "top_p", "gpt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qs := modelSearchQuery(tt.params, tt.parameter)
			if got := qs.Get("parameter"); got != tt.wantParam {
				t.Fatalf("parameter = %q, want %q", got, tt.wantParam)
			}
			if got := qs.Get("q"); got != tt.wantQ {
				t.Fatalf("q = %q, want %q", got, tt.wantQ)
			}
			if tt.parameter == "" && qs.Has("parameter") {
				t.Fatal("parameter must be omitted when empty")
			}
		})
	}
}
