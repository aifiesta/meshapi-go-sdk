# Release v1.0.476

> ⚠️ Breaking changes in this release.

## Endpoints added

- DELETE /v1/connectors/{toolkit}/end-users/connections
- GET /v1/connectors/{toolkit}/end-users/connections
- GET /v1/models/{model_id}/parameters
- GET /v1/usage/requests/{request_id}/polls
- POST /v1/connectors/{toolkit}/end-users/connections
- POST /v1/decisions

## Endpoints changed

- POST /v1/rerank -> 404

## Schemas changed

- EffectiveLimits.key_spend_cap_period
- KeyIntrospection.paused
- ModelPricing.provider_discount
- RerankResponse — every operation returning or accepting it changes shape
- RerankResult — every operation returning or accepting it changes shape
- RerankSpan — every operation returning or accepting it changes shape
- RerankUsage — every operation returning or accepting it changes shape
- ToolFunction.strict
- UsageEventOut.job_duration_ms
- UsageEventOut.parent_request_id

## Parameters added

- GET /v1/models/search ?parameter

_STUB: this is a generated placeholder; full reference, changelog and SDK content is produced by a later automated step._
