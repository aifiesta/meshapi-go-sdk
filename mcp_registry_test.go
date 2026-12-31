package meshapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestMCPRegistryApprovedResponse_Decode(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantLabels []string
		find       string
		wantFound  bool
		wantTools  []string
	}{
		{
			name:       "empty",
			body:       `{"data":[]}`,
			wantLabels: []string{},
			find:       "github",
			wantFound:  false,
		},
		{
			name:       "server without tool list",
			body:       `{"data":[{"label":"github"}]}`,
			wantLabels: []string{"github"},
			find:       "github",
			wantFound:  true,
		},
		{
			name:       "server with tool list",
			body:       `{"data":[{"label":"github"},{"label":"docs","tools":["search","fetch"]}]}`,
			wantLabels: []string{"github", "docs"},
			find:       "docs",
			wantFound:  true,
			wantTools:  []string{"search", "fetch"},
		},
		{
			name:       "unknown label",
			body:       `{"data":[{"label":"github"}]}`,
			wantLabels: []string{"github"},
			find:       "slack",
			wantFound:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp MCPRegistryApprovedResponse
			if err := json.Unmarshal([]byte(tt.body), &resp); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if got := resp.Labels(); !reflect.DeepEqual(got, tt.wantLabels) {
				t.Errorf("Labels() = %v, want %v", got, tt.wantLabels)
			}
			srv, ok := resp.Find(tt.find)
			if ok != tt.wantFound {
				t.Fatalf("Find(%q) found = %v, want %v", tt.find, ok, tt.wantFound)
			}
			if ok && !reflect.DeepEqual(srv.Tools, tt.wantTools) {
				t.Errorf("Tools = %v, want %v", srv.Tools, tt.wantTools)
			}
		})
	}
}

func TestMCPRegistryApprovedResponse_NilSafe(t *testing.T) {
	var resp *MCPRegistryApprovedResponse
	if got := resp.Labels(); got != nil {
		t.Errorf("Labels() on nil = %v, want nil", got)
	}
	if _, ok := resp.Find("github"); ok {
		t.Error("Find on nil reported found")
	}
}

func TestApprovedMCPServer_OmitsEmptyTools(t *testing.T) {
	b, err := json.Marshal(ApprovedMCPServer{Label: "github"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(b) != `{"label":"github"}` {
		t.Errorf("got %s", b)
	}
}
