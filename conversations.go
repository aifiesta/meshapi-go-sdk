package meshapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// ConversationsResource groups the /v1/conversations endpoints.
//
// A stored conversation keeps its items on the server, so later chat
// completions, Responses and Messages calls can refer to it by id through
// their conversation field.
type ConversationsResource struct {
	http *httpClient
}

// requireID returns an error when a path parameter is empty or blank.
func requireID(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("meshapi: %s is required", name)
	}
	return nil
}

// withQuery appends encoded query parameters to path. It returns path
// unchanged when q is empty.
func withQuery(path string, q url.Values) string {
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

const conversationsPath = "/v1/conversations"

func conversationPath(conversationID string) string {
	return conversationsPath + "/" + url.PathEscape(conversationID)
}

func conversationItemsPath(conversationID string) string {
	return conversationPath(conversationID) + "/items"
}

func conversationCompactPath(conversationID string) string {
	return conversationPath(conversationID) + "/compact"
}

func conversationTurnClosePath(conversationID, turnID string) string {
	return conversationPath(conversationID) + "/turns/" + url.PathEscape(turnID) + "/close"
}

// Create creates a stored conversation.
//
// POST /v1/conversations. The body is sent as JSON; pass nil to send an empty object.
func (r *ConversationsResource) Create(ctx context.Context, body any) (json.RawMessage, error) {
	if body == nil {
		body = map[string]any{}
	}
	var out json.RawMessage
	if err := r.http.post(ctx, conversationsPath, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// List lists stored conversations.
//
// GET /v1/conversations. query is optional and is passed through as URL query parameters.
func (r *ConversationsResource) List(ctx context.Context, query url.Values) (json.RawMessage, error) {
	var out json.RawMessage
	if err := r.http.get(ctx, withQuery(conversationsPath, query), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get retrieves one stored conversation.
//
// GET /v1/conversations/{conversation_id}.
func (r *ConversationsResource) Get(ctx context.Context, conversationID string) (json.RawMessage, error) {
	if err := requireID("conversation_id", conversationID); err != nil {
		return nil, err
	}
	var out json.RawMessage
	if err := r.http.get(ctx, conversationPath(conversationID), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete deletes a stored conversation.
//
// DELETE /v1/conversations/{conversation_id}.
func (r *ConversationsResource) Delete(ctx context.Context, conversationID string) (json.RawMessage, error) {
	if err := requireID("conversation_id", conversationID); err != nil {
		return nil, err
	}
	var out json.RawMessage
	if err := r.http.delete(ctx, conversationPath(conversationID), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddItems adds items to a stored conversation.
//
// POST /v1/conversations/{conversation_id}/items.
func (r *ConversationsResource) AddItems(ctx context.Context, conversationID string, body any) (json.RawMessage, error) {
	if err := requireID("conversation_id", conversationID); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	var out json.RawMessage
	if err := r.http.post(ctx, conversationItemsPath(conversationID), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListItems lists the items of a stored conversation.
//
// GET /v1/conversations/{conversation_id}/items. query is optional.
func (r *ConversationsResource) ListItems(ctx context.Context, conversationID string, query url.Values) (json.RawMessage, error) {
	if err := requireID("conversation_id", conversationID); err != nil {
		return nil, err
	}
	var out json.RawMessage
	if err := r.http.get(ctx, withQuery(conversationItemsPath(conversationID), query), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteItems deletes the items of a stored conversation.
//
// DELETE /v1/conversations/{conversation_id}/items.
func (r *ConversationsResource) DeleteItems(ctx context.Context, conversationID string) (json.RawMessage, error) {
	if err := requireID("conversation_id", conversationID); err != nil {
		return nil, err
	}
	var out json.RawMessage
	if err := r.http.delete(ctx, conversationItemsPath(conversationID), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Compact compacts a stored conversation.
//
// POST /v1/conversations/{conversation_id}/compact. Pass nil to send an empty object.
func (r *ConversationsResource) Compact(ctx context.Context, conversationID string, body any) (json.RawMessage, error) {
	if err := requireID("conversation_id", conversationID); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	var out json.RawMessage
	if err := r.http.post(ctx, conversationCompactPath(conversationID), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CloseTurn closes a turn of a stored conversation.
//
// POST /v1/conversations/{conversation_id}/turns/{turn_id}/close. Pass nil to send an empty object.
func (r *ConversationsResource) CloseTurn(ctx context.Context, conversationID, turnID string, body any) (json.RawMessage, error) {
	if err := requireID("conversation_id", conversationID); err != nil {
		return nil, err
	}
	if err := requireID("turn_id", turnID); err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	var out json.RawMessage
	if err := r.http.post(ctx, conversationTurnClosePath(conversationID, turnID), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}
