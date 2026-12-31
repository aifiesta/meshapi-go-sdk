package meshapi

import "testing"

func modelsTestStr(s string) *string { return &s }
func modelsTestBool(b bool) *bool    { return &b }
func modelsTestInt(i int) *int       { return &i }

func TestModelPath(t *testing.T) {
	tests := []struct {
		name    string
		modelID string
		want    string
	}{
		{"brand and model", "openai/gpt-4o-mini", "/v1/models/openai/gpt-4o-mini"},
		{"dotted id", "anthropic/claude-haiku-4.5", "/v1/models/anthropic/claude-haiku-4.5"},
		{"space escaped", "openai/gpt 4o", "/v1/models/openai/gpt%204o"},
		{"question mark escaped", "openai/a?b", "/v1/models/openai/a%3Fb"},
		{"hash escaped", "openai/a#b", "/v1/models/openai/a%23b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelPath(tt.modelID); got != tt.want {
				t.Fatalf("modelPath(%q) = %q, want %q", tt.modelID, got, tt.want)
			}
		})
	}
}

func TestModelParametersPath(t *testing.T) {
	got := modelPath("openai/gpt-4o-mini") + "/parameters"
	want := "/v1/models/openai/gpt-4o-mini/parameters"
	if got != want {
		t.Fatalf("parameters path = %q, want %q", got, want)
	}
}

func TestBuildModelSearchQuery(t *testing.T) {
	tests := []struct {
		name      string
		params    ModelSearchParams
		parameter string
		want      string
	}{
		{"empty", ModelSearchParams{}, "", ""},
		{"parameter only", ModelSearchParams{}, "temperature", "parameter=temperature"},
		{"empty parameter not sent", ModelSearchParams{Q: modelsTestStr("gpt")}, "", "q=gpt"},
		{
			"all fields",
			ModelSearchParams{
				Q:              modelsTestStr("gpt"),
				Free:           modelsTestBool(false),
				Discounted:     modelsTestBool(true),
				InputModality:  []string{"text", "image"},
				OutputModality: []string{"text"},
				Brand:          []string{"openai"},
				Sort:           modelsTestStr("price"),
				Order:          modelsTestStr("asc"),
				Limit:          modelsTestInt(10),
				Offset:         modelsTestInt(20),
			},
			"top_p",
			"brand=openai&discounted=true&free=false&input_modality=text&input_modality=image&limit=10&offset=20&order=asc&output_modality=text&parameter=top_p&q=gpt&sort=price",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildModelSearchQuery(tt.params, tt.parameter).Encode(); got != tt.want {
				t.Fatalf("query = %q, want %q", got, tt.want)
			}
		})
	}
}
