package meshapi

import (
	"encoding/json"
	"testing"
)

func TestModelPath(t *testing.T) {
	tests := []struct {
		name    string
		modelID string
		suffix  string
		want    string
	}{
		{"detail keeps slash", "openai/gpt-4o-mini", "", "/v1/models/openai/gpt-4o-mini"},
		{"parameters suffix", "openai/gpt-4o-mini", "/parameters", "/v1/models/openai/gpt-4o-mini/parameters"},
		{"escapes reserved chars", "brand/a b?c", "/parameters", "/v1/models/brand/a%20b%3Fc/parameters"},
		{"no slash", "plain", "/parameters", "/v1/models/plain/parameters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelPath(tt.modelID, tt.suffix); got != tt.want {
				t.Fatalf("modelPath(%q, %q) = %q, want %q", tt.modelID, tt.suffix, got, tt.want)
			}
		})
	}
}

func TestModelParametersDecode(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantSupport string
		wantProv    int
		wantPub     bool
	}{
		{
			name:        "all",
			body:        `{"published":true,"parameters":[{"name":"temperature","support":"all","providers":["openai"],"defaults":{"chat":1}}]}`,
			wantSupport: ParameterSupportAll,
			wantProv:    1,
			wantPub:     true,
		},
		{
			name:        "unknown names no provider",
			body:        `{"published":false,"parameters":[{"name":"seed","support":"unknown"}]}`,
			wantSupport: ParameterSupportUnknown,
			wantProv:    0,
			wantPub:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p ModelParameters
			if err := json.Unmarshal([]byte(tt.body), &p); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if p.Published != tt.wantPub {
				t.Fatalf("published = %v, want %v", p.Published, tt.wantPub)
			}
			if len(p.Parameters) != 1 {
				t.Fatalf("len(parameters) = %d, want 1", len(p.Parameters))
			}
			if p.Parameters[0].Support != tt.wantSupport {
				t.Fatalf("support = %q, want %q", p.Parameters[0].Support, tt.wantSupport)
			}
			if len(p.Parameters[0].Providers) != tt.wantProv {
				t.Fatalf("providers = %v, want %d", p.Parameters[0].Providers, tt.wantProv)
			}
		})
	}
}

func TestProviderDiscountDecode(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantNil  bool
		wantProv string
		wantPct  string
	}{
		{"present", `{"provider_discount":{"provider":"bedrock","discount_pct":"10.00"}}`, false, "bedrock", "10.00"},
		{"absent", `{}`, true, "", ""},
		{"null", `{"provider_discount":null}`, true, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v struct {
				ProviderDiscount *ProviderDiscount `json:"provider_discount"`
			}
			if err := json.Unmarshal([]byte(tt.body), &v); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if (v.ProviderDiscount == nil) != tt.wantNil {
				t.Fatalf("nil = %v, want %v", v.ProviderDiscount == nil, tt.wantNil)
			}
			if v.ProviderDiscount != nil {
				if v.ProviderDiscount.Provider != tt.wantProv || v.ProviderDiscount.DiscountPct != tt.wantPct {
					t.Fatalf("got %+v", *v.ProviderDiscount)
				}
			}
		})
	}
}
