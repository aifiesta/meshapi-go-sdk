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
		{"brand slash model", "openai/gpt-4o-mini", "/v1/models/openai/gpt-4o-mini"},
		{"bare id", "gpt-4o-mini", "/v1/models/gpt-4o-mini"},
		{"space escaped", "openai/my model", "/v1/models/openai/my%20model"},
		{"question mark escaped", "openai/a?b", "/v1/models/openai/a%3Fb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelPath(tt.modelID); got != tt.want {
				t.Errorf("modelPath(%q) = %q, want %q", tt.modelID, got, tt.want)
			}
		})
	}
}

func TestModelParametersPath(t *testing.T) {
	tests := []struct {
		name    string
		modelID string
		want    string
	}{
		{"brand slash model", "openai/gpt-4o-mini", "/v1/models/openai/gpt-4o-mini/parameters"},
		{"second model", "anthropic/claude-haiku-4.5", "/v1/models/anthropic/claude-haiku-4.5/parameters"},
		{"hash escaped", "openai/a#b", "/v1/models/openai/a%23b/parameters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelParametersPath(tt.modelID); got != tt.want {
				t.Errorf("modelParametersPath(%q) = %q, want %q", tt.modelID, got, tt.want)
			}
		})
	}
}

func TestModelParameters_Decode(t *testing.T) {
	body := `{"model_id":"openai/gpt-4o-mini","published":true,"parameters":[{"name":"temperature","description":"Sampling temperature","schema":{"type":"number"},"defaults":{"/v1/chat/completions":1},"support":"all","providers":["openai"]},{"name":"seed","support":"unknown"}]}`
	var p ModelParameters
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if p.ModelID != "openai/gpt-4o-mini" || !p.Published {
		t.Fatalf("unexpected header fields: %+v", p)
	}
	if len(p.Parameters) != 2 {
		t.Fatalf("got %d parameters, want 2", len(p.Parameters))
	}
	if string(p.Parameters[0].Defaults["/v1/chat/completions"]) != "1" {
		t.Errorf("default = %s, want 1", p.Parameters[0].Defaults["/v1/chat/completions"])
	}
	if len(p.Parameters[1].Providers) != 0 {
		t.Errorf("unknown parameter should name no provider, got %v", p.Parameters[1].Providers)
	}
}

func TestModelParameters_Supported(t *testing.T) {
	tests := []struct {
		name   string
		params *ModelParameters
		want   []string
	}{
		{"nil", nil, nil},
		{"empty", &ModelParameters{}, nil},
		{
			"only all counts",
			&ModelParameters{Parameters: []ModelParameter{
				{Name: "temperature", Support: ParameterSupportAll},
				{Name: "top_p", Support: ParameterSupportSome},
				{Name: "stop", Support: ParameterSupportNone},
				{Name: "seed", Support: ParameterSupportUnknown},
				{Name: "max_tokens", Support: ParameterSupportAll},
			}},
			[]string{"temperature", "max_tokens"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.params.Supported(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Supported() = %v, want %v", got, tt.want)
			}
		})
	}
}
