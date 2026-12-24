package meshapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestMCPRegistryApproved_Decode(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantLabels []string
		wantTools  [][]string
	}{
		{
			name:       "empty list",
			body:       `{"servers":[]}`,
			wantLabels: []string{},
			wantTools:  [][]string{},
		},
		{
			name:       "server without tool list",
			body:       `{"servers":[{"label":"github"}]}`,
			wantLabels: []string{"github"},
			wantTools:  [][]string{nil},
		},
		{
			name:       "servers with tools",
			body:       `{"servers":[{"label":"github","tools":["search_issues"]},{"label":"docs","tools":["read","list"]}]}`,
			wantLabels: []string{"github", "docs"},
			wantTools:  [][]string{{"search_issues"}, {"read", "list"}},
		},
		{
			name:       "unknown fields are ignored",
			body:       `{"servers":[{"label":"github","extra":true}]}`,
			wantLabels: []string{"github"},
			wantTools:  [][]string{nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got MCPRegistryApproved
			if err := json.Unmarshal([]byte(tt.body), &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if labels := got.Labels(); !reflect.DeepEqual(labels, tt.wantLabels) {
				t.Errorf("Labels() = %v, want %v", labels, tt.wantLabels)
			}
			if len(got.Servers) != len(tt.wantTools) {
				t.Fatalf("got %d servers, want %d", len(got.Servers), len(tt.wantTools))
			}
			for i, s := range got.Servers {
				if !reflect.DeepEqual(s.Tools, tt.wantTools[i]) {
					t.Errorf("server %d tools = %v, want %v", i, s.Tools, tt.wantTools[i])
				}
			}
		})
	}
}

func TestMCPRegistryApproved_NilLabels(t *testing.T) {
	var a *MCPRegistryApproved
	if got := a.Labels(); got != nil {
		t.Errorf("nil receiver Labels() = %v, want nil", got)
	}
}
