---
trigger: always_on
---

# Implementation Rules

## Minimal change principle

Implement the smallest change that correctly solves the task.

Do not:

* refactor unrelated code
* rename unrelated functions
* change unrelated APIs
* upgrade dependencies unnecessarily
* reformat unrelated files
* restructure unrelated directories

## Backward compatibility

Before changing:

* API contracts
* database schemas
* function signatures
* public interfaces
* configuration

identify potential consumers.

Never introduce breaking changes silently.

## Error handling

Never:

* swallow errors
* ignore errors silently
* return success after failure
* hide important errors
* use empty error handlers

Handle errors explicitly.

## Context

For Go code:

* propagate `context.Context`
* respect cancellation
* avoid unnecessary background contexts
* do not leak goroutines

## Configuration

Use environment/configuration for environment-specific values.

Never hardcode:

* credentials
* secrets
* production URLs
* database passwords
* API keys

## Code quality

Prefer:

* readable code
* explicit behavior
* small focused functions
* meaningful names
* simple control flow

Avoid abstractions that do not solve a real problem.
