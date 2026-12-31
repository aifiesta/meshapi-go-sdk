package meshapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestApprovedMCPServersResponse_Decode(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantLabels []string
		wantTools  [][]string
	}{
		{
			name:       "empty list",
			body:       `{"data":[]}`,
			wantLabels: []string{},
			wantTools:  [][]string{},
		},
		{
			name:       "server without tool list",
			body:       `{"data":[{"label":"github"}]}`,
			wantLabels: []string{"github"},
			wantTools:  [][]string{nil},
		},
		{
			name:       "servers with tool lists",
			body:       `{"data":[{"label":"github","tools":["search_issues"]},{"label":"docs","tools":["read","write"]}]}`,
			wantLabels: []string{"github", "docs"},
			wantTools:  [][]string{{"search_issues"}, {"read", "write"}},
		},
		{
			name:       "unknown fields are ignored",
			body:       `{"data":[{"label":"docs","extra":true}]}`,
			wantLabels: []string{"docs"},
			wantTools:  [][]string{nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got ApprovedMCPServersResponse
			if err := json.Unmarshal([]byte(tt.body), &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if labels := got.Labels(); !reflect.DeepEqual(labels, tt.wantLabels) {
				t.Errorf("labels = %v, want %v", labels, tt.wantLabels)
			}
			if len(got.Data) != len(tt.wantTools) {
				t.Fatalf("len(data) = %d, want %d", len(got.Data), len(tt.wantTools))
			}
			for i, s := range got.Data {
				if !reflect.DeepEqual(s.Tools, tt.wantTools[i]) {
					t.Errorf("data[%d].tools = %v, want %v", i, s.Tools, tt.wantTools[i])
				}
			}
		})
	}
}

func TestApprovedMCPServersResponse_LabelsNil(t *testing.T) {
	var r *ApprovedMCPServersResponse
	if got := r.Labels(); got != nil {
		t.Errorf("Labels() on nil = %v, want nil", got)
	}
}

func TestApprovedMCPServer_EncodeOmitsEmptyTools(t *testing.T) {
	tests := []struct {
		name string
		in   ApprovedMCPServer
		want string
	}{
		{"no tools", ApprovedMCPServer{Label: "github"}, `{"label":"github"}`},
		{"with tools", ApprovedMCPServer{Label: "github", Tools: []string{"a"}}, `{"label":"github","tools":["a"]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.in)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(b) != tt.want {
				t.Errorf("got %s, want %s", b, tt.want)
			}
		})
	}
}
