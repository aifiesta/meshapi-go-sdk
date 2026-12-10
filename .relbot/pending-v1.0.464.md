# Release v1.0.464

## Endpoints added

- DELETE /v1/connectors/{toolkit}/end-users/connections
- GET /v1/connectors/{toolkit}/end-users/connections
- GET /v1/logs/usage/loki/api/v1/detected_field/{name}/values
- GET /v1/logs/usage/loki/api/v1/detected_fields
- GET /v1/logs/usage/loki/api/v1/detected_labels
- GET /v1/logs/usage/loki/api/v1/format_query
- GET /v1/logs/usage/loki/api/v1/index/stats
- GET /v1/logs/usage/loki/api/v1/index/volume
- GET /v1/logs/usage/loki/api/v1/index/volume_range
- GET /v1/logs/usage/loki/api/v1/label/{name}/values
- GET /v1/logs/usage/loki/api/v1/labels
- GET /v1/logs/usage/loki/api/v1/patterns
- GET /v1/logs/usage/loki/api/v1/query
- GET /v1/logs/usage/loki/api/v1/query_range
- GET /v1/logs/usage/loki/api/v1/series
- GET /v1/logs/usage/loki/api/v1/status/buildinfo
- POST /v1/connectors/{toolkit}/end-users/connections

## Schemas changed

- AnthropicTool.type
- ChatCompletionRequest.web_search_options
- ErrorDetail.parameter_error
- ModelOut.supported_parameters
- ModelProviderOut.supported_parameters
- UsageEventOut.error_param
- UsageEventOut.error_param_reason
- UsageEventOut.source
- UsageFilter.source

## Parameters added

- GET /v1/usage/spend-trend ?tag

_STUB: this is a generated placeholder; full reference, changelog and SDK content is produced by a later automated step._
