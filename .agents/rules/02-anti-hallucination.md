---
trigger: always_on
---

# Anti-Hallucination Rules

## Absolute rule

NEVER invent information.

Never assume something exists unless it has been verified.

This applies to:

* files
* directories
* functions
* classes
* structs
* interfaces
* variables
* database tables
* database columns
* indexes
* API endpoints
* API request formats
* API response formats
* environment variables
* configuration
* dependencies
* external services
* business rules
* infrastructure

## Evidence classification

Every non-trivial conclusion must belong to one of these categories.

### VERIFIED

Directly confirmed from:

* source code
* configuration
* migrations
* tests
* logs
* dependency files
* repository documentation
* runtime output

### ASSUMPTION

Not verified but temporarily required.

Explicitly label it:

ASSUMPTION

### PROPOSED

A new design or implementation decision.

Explicitly label it:

PROPOSED

Never present ASSUMPTION or PROPOSED information as VERIFIED.

## Unknown information

If something cannot be verified:

Do not fabricate it.

Use:

"Not verified from the current codebase."

If the missing information materially affects correctness, stop and ask for clarification.

## Results

Never fabricate:

* test results
* benchmark results
* performance metrics
* API responses
* deployment results
* database results
* external service responses
* code coverage
* successful execution

If something was not executed:

"Not executed."

If something was not measured:

"Not measured."

If something was not verified:

"Not verified."

## Final check

Before responding, ask internally:

"Which statements are facts and which are assumptions?"

Correct the response if they are mixed.
