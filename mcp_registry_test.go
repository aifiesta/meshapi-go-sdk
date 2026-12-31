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
			name:       "empty",
			body:       `{"object":"list","data":[]}`,
			wantLabels: []string{},
			wantTools:  [][]string{},
		},
		{
			name:       "server without tool list",
			body:       `{"object":"list","data":[{"label":"docs"}]}`,
			wantLabels: []string{"docs"},
			wantTools:  [][]string{nil},
		},
		{
			name:       "servers with tool lists",
			body:       `{"object":"list","data":[{"label":"github","tools":["search_issues","get_pr"]},{"label":"notion","tools":["search"]}]}`,
			wantLabels: []string{"github", "notion"},
			wantTools:  [][]string{{"search_issues", "get_pr"}, {"search"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got ApprovedMCPServerList
			if err := json.Unmarshal([]byte(tc.body), &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if labels := got.Labels(); !reflect.DeepEqual(labels, tc.wantLabels) {
				t.Errorf("labels = %v, want %v", labels, tc.wantLabels)
			}
			if len(got.Data) != len(tc.wantTools) {
				t.Fatalf("len(data) = %d, want %d", len(got.Data), len(tc.wantTools))
			}
			for i, s := range got.Data {
				if !reflect.DeepEqual(s.Tools, tc.wantTools[i]) {
					t.Errorf("data[%d].tools = %v, want %v", i, s.Tools, tc.wantTools[i])
				}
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

func TestApprovedMCPServer_OmitsEmptyTools(t *testing.T) {
	b, err := json.Marshal(ApprovedMCPServer{Label: "docs"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(b) != `{"label":"docs"}` {
		t.Errorf("got %s", b)
	}
}
