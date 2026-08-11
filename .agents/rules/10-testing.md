---
trigger: always_on
---

# Testing Rules

## Test before claiming success

After implementation, run relevant validation.

Depending on the change:

* unit tests
* integration tests
* API tests
* build
* lint
* static analysis
* migration validation
* benchmark
* race detection

## Never fabricate results

Only report commands actually executed.

Example:

go test ./... — PASS

only if the command was actually executed and passed.

Otherwise report:

"Not executed."

## Test behavior

Tests should validate behavior, not implementation details unnecessarily.

Prioritize:

* success paths
* validation failures
* authorization failures
* error handling
* edge cases
* concurrency where relevant

## Existing tests

Do not delete or weaken tests simply because they fail after implementation.

Determine whether:

* implementation is wrong
* test is wrong
* requirement changed

## Race conditions

For concurrent Go code, use race detection where appropriate.

## Integration tests

Use real dependencies where integration behavior matters.

Do not mock everything.

## Regression testing

When fixing a bug:

1. Reproduce the bug.
2. Add a regression test.
3. Implement the fix.
4. Verify the regression test.
5. Run relevant existing tests.
