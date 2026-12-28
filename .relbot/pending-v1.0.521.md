# Release v1.0.521

> ⚠️ Breaking changes in this release.

## Endpoints added

- DELETE /v1/conversations/{conversation_id}
- DELETE /v1/conversations/{conversation_id}/items
- DELETE /v1/memories/bindings/{binding_id}
- GET /v1/conversations
- GET /v1/conversations/{conversation_id}
- GET /v1/conversations/{conversation_id}/items
- GET /v1/memories/bindings
- POST /v1/conversations
- POST /v1/conversations/{conversation_id}/compact
- POST /v1/conversations/{conversation_id}/items
- POST /v1/conversations/{conversation_id}/turns/{turn_id}/close
- POST /v1/memories/bindings
- POST /v1/memories/bindings/preview
- POST /v1/memories/{slug_or_id}/copy-to-org

## Endpoints changed

- POST /v1/rerank -> 404

## Schemas changed

- AnthropicCountTokensRequest.conversation
- AnthropicCountTokensRequest.session_id
- AnthropicMessagesRequest.conversation
- AnthropicMessagesRequest.session_id
- ChatCompletionRequest.conversation
- CreateMemoryRequest.scope
- MemoryDetail.can_edit
- MemorySummary.can_edit
- RerankResponse — every operation returning or accepting it changes shape
- RerankResult — every operation returning or accepting it changes shape
- RerankSpan — every operation returning or accepting it changes shape
- RerankUsage — every operation returning or accepting it changes shape
- ResponsesRequest.conversation

_STUB: this is a generated placeholder; full reference, changelog and SDK content is produced by a later automated step._
