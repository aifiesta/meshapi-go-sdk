package meshapi

import (
	"encoding/json"
	"testing"
	"time"
)

func TestLogsUsagePath(t *testing.T) {
	start := time.Unix(0, 1000)
	end := time.Unix(0, 2000)

	tests := []struct {
		name   string
		suffix string
		params *LogsUsageParams
		want   string
	}{
		{"nil params", "/labels", nil, "/v1/logs/usage/loki/api/v1/labels"},
		{"empty params", "/status/buildinfo", &LogsUsageParams{}, "/v1/logs/usage/loki/api/v1/status/buildinfo"},
		{"instant query", "/query", &LogsUsageParams{Query: `{service="usage"}`, Limit: 10},
			"/v1/logs/usage/loki/api/v1/query?limit=10&query=%7Bservice%3D%22usage%22%7D"},
		{"range query", "/query_range", &LogsUsageParams{Query: "x", Start: start, End: end, Step: "60s", Direction: "backward"},
			"/v1/logs/usage/loki/api/v1/query_range?direction=backward&end=2000&query=x&start=1000&step=60s"},
		{"series match", "/series", &LogsUsageParams{Match: []string{"a", "b"}, Since: "1h"},
			"/v1/logs/usage/loki/api/v1/series?match%5B%5D=a&match%5B%5D=b&since=1h"},
		{"zero limit omitted", "/patterns", &LogsUsageParams{Query: "q", Limit: 0},
			"/v1/logs/usage/loki/api/v1/patterns?query=q"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := logsUsagePath(tt.suffix, tt.params); got != tt.want {
				t.Errorf("logsUsagePath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLokiResponseDecode(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus string
		wantData   bool
	}{
		{"labels", `{"status":"success","data":["model","status"]}`, "success", true},
		{"streams", `{"status":"success","data":{"resultType":"streams","result":[]}}`, "success", true},
		{"no data", `{"status":"error"}`, "error", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r LokiResponse
			if err := json.Unmarshal([]byte(tt.body), &r); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if r.Status != tt.wantStatus {
				t.Errorf("Status = %q, want %q", r.Status, tt.wantStatus)
			}
			if (len(r.Data) > 0) != tt.wantData {
				t.Errorf("Data present = %v, want %v", len(r.Data) > 0, tt.wantData)
			}
		})
	}
}

func TestLokiBuildInfoDecode(t *testing.T) {
	var b LokiBuildInfo
	if err := json.Unmarshal([]byte(`{"version":"3.0.0","revision":"abc"}`), &b); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if b.Version != "3.0.0" || b.Revision != "abc" {
		t.Errorf("got %+v", b)
	}
}
