package meshapi

import (
	"reflect"
	"testing"
)

func TestModelPath(t *testing.T) {
	tests := []struct {
		name    string
		modelID string
		want    string
	}{
		{"brand and model", "openai/gpt-4o-mini", "/v1/models/openai/gpt-4o-mini"},
		{"single segment", "auto", "/v1/models/auto"},
		{"escapes reserved", "a b/c?d", "/v1/models/a%20b/c%3Fd"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := modelPath(tc.modelID); got != tc.want {
				t.Fatalf("modelPath(%q) = %q, want %q", tc.modelID, got, tc.want)
			}
		})
	}
}

func TestModelParametersPath(t *testing.T) {
	got := modelPath("anthropic/claude-haiku-4.5") + "/parameters"
	want := "/v1/models/anthropic/claude-haiku-4.5/parameters"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBuildModelSearchQuery(t *testing.T) {
	q := "gpt"
	free := true
	limit := 10
	tests := []struct {
		name       string
		params     ModelSearchParams
		parameters []string
		want       map[string][]string
	}{
		{
			name: "empty",
			want: map[string][]string{},
		},
		{
			name:   "existing filters unchanged",
			params: ModelSearchParams{Q: &q, Free: &free, Limit: &limit, Brand: []string{"openai"}},
			want: map[string][]string{
				"q":     {"gpt"},
				"free":  {"true"},
				"limit": {"10"},
				"brand": {"openai"},
			},
		},
		{
			name:       "repeatable parameter",
			parameters: []string{"tools", "response_format"},
			want: map[string][]string{
				"parameter": {"tools", "response_format"},
			},
		},
		{
			name:       "blank parameter skipped",
			parameters: []string{"", "tools"},
			want: map[string][]string{
				"parameter": {"tools"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildModelSearchQuery(tc.params, tc.parameters)
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for k, v := range tc.want {
				if !reflect.DeepEqual(got[k], v) {
					t.Fatalf("key %q: got %v, want %v", k, got[k], v)
				}
			}
		})
	}
}
