package meshapi

import (
	"context"
	"net/url"
	"testing"
)

func TestConversationPaths(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"conversation", conversationPath("conv_1"), "/v1/conversations/conv_1"},
		{"conversation escaped", conversationPath("a/b"), "/v1/conversations/a%2Fb"},
		{"items", conversationItemsPath("conv_1"), "/v1/conversations/conv_1/items"},
		{"compact", conversationCompactPath("conv_1"), "/v1/conversations/conv_1/compact"},
		{"close turn", conversationTurnClosePath("conv_1", "turn_2"), "/v1/conversations/conv_1/turns/turn_2/close"},
		{"close turn escaped", conversationTurnClosePath("c 1", "t/2"), "/v1/conversations/c%201/turns/t%2F2/close"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestWithQuery(t *testing.T) {
	tests := []struct {
		name  string
		query url.Values
		want  string
	}{
		{"nil", nil, "/v1/conversations"},
		{"empty", url.Values{}, "/v1/conversations"},
		{"one", url.Values{"limit": {"10"}}, "/v1/conversations?limit=10"},
		{"sorted", url.Values{"b": {"2"}, "a": {"1"}}, "/v1/conversations?a=1&b=2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := withQuery(conversationsPath, tt.query); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRequireID(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"empty", "", true},
		{"blank", "   ", true},
		{"set", "conv_1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := requireID("conversation_id", tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConversationsRejectEmptyIDs(t *testing.T) {
	r := &ConversationsResource{}
	ctx := context.Background()
	tests := []struct {
		name string
		call func() error
	}{
		{"Get", func() error { _, err := r.Get(ctx, ""); return err }},
		{"Delete", func() error { _, err := r.Delete(ctx, ""); return err }},
		{"AddItems", func() error { _, err := r.AddItems(ctx, "", nil); return err }},
		{"ListItems", func() error { _, err := r.ListItems(ctx, "", nil); return err }},
		{"DeleteItems", func() error { _, err := r.DeleteItems(ctx, ""); return err }},
		{"Compact", func() error { _, err := r.Compact(ctx, "", nil); return err }},
		{"CloseTurn no conversation", func() error { _, err := r.CloseTurn(ctx, "", "turn_1", nil); return err }},
		{"CloseTurn no turn", func() error { _, err := r.CloseTurn(ctx, "conv_1", "", nil); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); err == nil {
				t.Fatal("expected an error for an empty id")
			}
		})
	}
}
