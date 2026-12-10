package meshapi

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"time"
)

// logsUsageBasePath is the root of the Loki-compatible usage log API.
const logsUsageBasePath = "/v1/logs/usage/loki/api/v1"

// LogsUsageResource reads usage_event records through the Loki-compatible
// paths under /v1/logs/usage. Each record describes one served request:
// requested and served model, token counts, cost, status, error code,
// request id, tags and trace ids. A record joins the request log on
// request_id.
//
// These endpoints use the same key scope as /v1/logs (logs:read).
type LogsUsageResource struct {
	http *httpClient
}

// LogsUsageParams holds the optional query parameters accepted by the
// usage log endpoints. Zero values are omitted from the request.
type LogsUsageParams struct {
	// Query is a LogQL expression (query, query_range, patterns, index
	// endpoints, format_query, detected_* endpoints).
	Query string
	// Start and End bound the time range. Sent as Unix nanoseconds.
	Start time.Time
	End   time.Time
	// Time is the evaluation instant for instant queries. Sent as Unix nanoseconds.
	Time time.Time
	// Since is a duration string relative to End (for example "1h").
	Since string
	// Limit caps the number of returned entries.
	Limit int
	// Direction is "forward" or "backward".
	Direction string
	// Step is the query resolution step for range queries (for example "60s").
	Step string
	// Match lists stream selectors, sent as repeated match[] parameters (series).
	Match []string
}

// LokiResponse is the generic Loki response envelope. Data is left raw
// because its shape depends on the endpoint (streams, matrix, label list,
// series list, stats, volume, patterns, detected fields).
type LokiResponse struct {
	Status string          `json:"status,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
}

// LokiBuildInfo is returned by GET /status/buildinfo.
type LokiBuildInfo struct {
	Version   string `json:"version,omitempty"`
	Revision  string `json:"revision,omitempty"`
	Branch    string `json:"branch,omitempty"`
	BuildUser string `json:"buildUser,omitempty"`
	BuildDate string `json:"buildDate,omitempty"`
	GoVersion string `json:"goVersion,omitempty"`
}

func (p *LogsUsageParams) values() url.Values {
	v := url.Values{}
	if p == nil {
		return v
	}
	if p.Query != "" {
		v.Set("query", p.Query)
	}
	if !p.Start.IsZero() {
		v.Set("start", strconv.FormatInt(p.Start.UnixNano(), 10))
	}
	if !p.End.IsZero() {
		v.Set("end", strconv.FormatInt(p.End.UnixNano(), 10))
	}
	if !p.Time.IsZero() {
		v.Set("time", strconv.FormatInt(p.Time.UnixNano(), 10))
	}
	if p.Since != "" {
		v.Set("since", p.Since)
	}
	if p.Limit > 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Direction != "" {
		v.Set("direction", p.Direction)
	}
	if p.Step != "" {
		v.Set("step", p.Step)
	}
	for _, m := range p.Match {
		v.Add("match[]", m)
	}
	return v
}

// logsUsagePath joins the usage log base path, a suffix and encoded params.
func logsUsagePath(suffix string, p *LogsUsageParams) string {
	path := logsUsageBasePath + suffix
	if q := p.values().Encode(); q != "" {
		path += "?" + q
	}
	return path
}

func (r *LogsUsageResource) getLoki(ctx context.Context, suffix string, p *LogsUsageParams) (*LokiResponse, error) {
	var out LokiResponse
	if err := r.http.get(ctx, logsUsagePath(suffix, p), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Query runs an instant LogQL query (GET /v1/logs/usage/loki/api/v1/query).
func (r *LogsUsageResource) Query(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/query", p)
}

// QueryRange runs a LogQL query over a time range (GET .../query_range).
func (r *LogsUsageResource) QueryRange(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/query_range", p)
}

// Labels lists label names (GET .../labels).
func (r *LogsUsageResource) Labels(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/labels", p)
}

// LabelValues lists values for one label (GET .../label/{name}/values).
func (r *LogsUsageResource) LabelValues(ctx context.Context, name string, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/label/"+url.PathEscape(name)+"/values", p)
}

// Series lists streams matching the Match selectors (GET .../series).
func (r *LogsUsageResource) Series(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/series", p)
}

// DetectedFields lists fields detected in matching records (GET .../detected_fields).
func (r *LogsUsageResource) DetectedFields(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/detected_fields", p)
}

// DetectedFieldValues lists values for one detected field (GET .../detected_field/{name}/values).
func (r *LogsUsageResource) DetectedFieldValues(ctx context.Context, name string, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/detected_field/"+url.PathEscape(name)+"/values", p)
}

// DetectedLabels lists labels detected in matching streams (GET .../detected_labels).
func (r *LogsUsageResource) DetectedLabels(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/detected_labels", p)
}

// FormatQuery returns the formatted form of a LogQL expression (GET .../format_query).
func (r *LogsUsageResource) FormatQuery(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/format_query", p)
}

// IndexStats returns index statistics for a selector (GET .../index/stats).
func (r *LogsUsageResource) IndexStats(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/index/stats", p)
}

// IndexVolume returns log volume for a selector (GET .../index/volume).
func (r *LogsUsageResource) IndexVolume(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/index/volume", p)
}

// IndexVolumeRange returns log volume over a time range (GET .../index/volume_range).
func (r *LogsUsageResource) IndexVolumeRange(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/index/volume_range", p)
}

// Patterns returns detected log patterns for a selector (GET .../patterns).
func (r *LogsUsageResource) Patterns(ctx context.Context, p *LogsUsageParams) (*LokiResponse, error) {
	return r.getLoki(ctx, "/patterns", p)
}

// BuildInfo returns the Loki-compatible build information (GET .../status/buildinfo).
func (r *LogsUsageResource) BuildInfo(ctx context.Context) (*LokiBuildInfo, error) {
	var out LokiBuildInfo
	if err := r.http.get(ctx, logsUsagePath("/status/buildinfo", nil), &out); err != nil {
		return nil, err
	}
	return &out, nil
}
