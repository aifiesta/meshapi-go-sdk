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
			body:       `{"object":"list","data":[]}`,
			wantLabels: []string{},
			wantTools:  [][]string{},
		},
		{
			name:       "server with tools",
			body:       `{"object":"list","data":[{"label":"github","tools":["search","read_file"]}]}`,
			wantLabels: []string{"github"},
			wantTools:  [][]string{{"search", "read_file"}},
		},
		{
			name:       "server without tool list",
			body:       `{"data":[{"label":"docs"},{"label":"crm","tools":["lookup"]}]}`,
			wantLabels: []string{"docs", "crm"},
			wantTools:  [][]string{nil, {"lookup"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp ApprovedMCPServersResponse
			if err := json.Unmarshal([]byte(tt.body), &resp); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if got := resp.Labels(); !reflect.DeepEqual(got, tt.wantLabels) {
				t.Errorf("Labels() = %v, want %v", got, tt.wantLabels)
			}
			if len(resp.Data) != len(tt.wantTools) {
				t.Fatalf("len(Data) = %d, want %d", len(resp.Data), len(tt.wantTools))
			}
			for i, s := range resp.Data {
				if !reflect.DeepEqual(s.Tools, tt.wantTools[i]) {
					t.Errorf("Data[%d].Tools = %v, want %v", i, s.Tools, tt.wantTools[i])
				}
			}
		})
	}
}

func TestApprovedMCPServersResponse_LabelsNil(t *testing.T) {
	var r *ApprovedMCPServersResponse
	if got := r.Labels(); got != nil {
		t.Errorf("nil receiver Labels() = %v, want nil", got)
	}
}

func TestApprovedMCPServer_EncodeOmitsEmptyTools(t *testing.T) {
	tests := []struct {
		name string
		in   ApprovedMCPServer
		want string
	}{
		{name: "no tools", in: ApprovedMCPServer{Label: "docs"}, want: `{"label":"docs"}`},
		{name: "tools", in: ApprovedMCPServer{Label: "crm", Tools: []string{"lookup"}}, want: `{"label":"crm","tools":["lookup"]}`},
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
