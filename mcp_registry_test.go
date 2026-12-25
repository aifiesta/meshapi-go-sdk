package meshapi

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestApprovedMCPServerList_Decode(t *testing.T) {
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
			name:       "server without tool limit",
			body:       `{"data":[{"label":"github"}]}`,
			wantLabels: []string{"github"},
			wantTools:  [][]string{nil},
		},
		{
			name:       "servers with tool lists",
			body:       `{"data":[{"label":"github","tools":["search_issues"]},{"label":"docs","tools":["read","search"]}]}`,
			wantLabels: []string{"github", "docs"},
			wantTools:  [][]string{{"search_issues"}, {"read", "search"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got ApprovedMCPServerList
			if err := json.Unmarshal([]byte(tt.body), &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if labels := got.Labels(); !reflect.DeepEqual(labels, tt.wantLabels) {
				t.Errorf("Labels() = %v, want %v", labels, tt.wantLabels)
			}
			tools := make([][]string, 0, len(got.Data))
			for _, s := range got.Data {
				tools = append(tools, s.Tools)
			}
			if !reflect.DeepEqual(tools, tt.wantTools) {
				t.Errorf("tools = %v, want %v", tools, tt.wantTools)
			}
		})
	}
}

func TestApprovedMCPServerList_LabelsNil(t *testing.T) {
	var l *ApprovedMCPServerList
	if got := l.Labels(); got != nil {
		t.Errorf("Labels() on nil = %v, want nil", got)
	}
}
