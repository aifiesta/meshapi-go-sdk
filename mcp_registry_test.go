package meshapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestApprovedMCPServersResponse_Decode(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		labels []string
	}{
		{name: "empty", body: `{"data":[]}`, labels: []string{}},
		{name: "one without tools", body: `{"data":[{"label":"github"}]}`, labels: []string{"github"}},
		{name: "two with tools", body: `{"data":[{"label":"github","tools":["search"]},{"label":"linear","tools":[]}]}`, labels: []string{"github", "linear"}},
		{name: "unknown fields ignored", body: `{"data":[{"label":"docs","extra":1}],"object":"list"}`, labels: []string{"docs"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var r ApprovedMCPServersResponse
			if err := json.Unmarshal([]byte(tc.body), &r); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if got := r.Labels(); !reflect.DeepEqual(got, tc.labels) {
				t.Fatalf("Labels() = %v, want %v", got, tc.labels)
			}
		})
	}
}

func TestApprovedMCPServersResponse_Allows(t *testing.T) {
	r := &ApprovedMCPServersResponse{Data: []ApprovedMCPServer{
		{Label: "github", Tools: []string{"search", "read_file"}},
		{Label: "docs"},
	}}
	tests := []struct {
		name  string
		resp  *ApprovedMCPServersResponse
		label string
		tool  string
		want  bool
	}{
		{name: "listed tool", resp: r, label: "github", tool: "search", want: true},
		{name: "unlisted tool", resp: r, label: "github", tool: "delete_repo", want: false},
		{name: "label only", resp: r, label: "github", want: true},
		{name: "no tool list allows any tool", resp: r, label: "docs", tool: "anything", want: true},
		{name: "unknown label", resp: r, label: "slack", want: false},
		{name: "nil response", resp: nil, label: "github", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.resp.Allows(tc.label, tc.tool); got != tc.want {
				t.Fatalf("Allows(%q, %q) = %v, want %v", tc.label, tc.tool, got, tc.want)
			}
		})
	}
}
