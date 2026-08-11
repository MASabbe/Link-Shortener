---
trigger: always_on
---

# API Rules

## API contract

Never invent an API contract.

Verify:

* endpoint
* HTTP method
* path parameters
* query parameters
* headers
* authentication
* request body
* response body
* status codes
* error format

Use the existing implementation or specification.

## HTTP status codes

Return status codes that represent the actual outcome.

Do not return HTTP 200 simply because the application itself did not crash.

## Response consistency

Preserve existing API response structures.

Do not change response schemas without checking consumers.

## Versioning

Respect the existing API versioning strategy.

Do not introduce a new version unnecessarily.

## Validation

Validate input at the application boundary.

Never trust:

* request body
* query parameters
* path parameters
* headers
* API keys

## Documentation

Swagger/OpenAPI documentation must reflect the actual implementation.

Never document endpoints that do not exist.

Never document unsupported configuration.

## Breaking changes

Before changing an existing API:

1. Search consumers.
2. Identify impact.
3. Determine migration requirements.
4. Preserve compatibility where possible.
