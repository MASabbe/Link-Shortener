---
trigger: always_on
---

# Final Validation Rules

Before declaring a task complete, perform a final review.

## Code

Verify:

* implementation matches the requirement
* no obvious dead code
* no debug statements
* no TODO introduced unnecessarily
* no accidental behavior changes

## Architecture

Verify:

* dependency direction
* feature boundaries
* no unnecessary coupling
* no infrastructure leaking into domain logic

## Security

Verify:

* no secrets
* authentication
* authorization
* validation
* sensitive logging

## Database

Verify:

* schema
* migration
* constraints
* indexes
* query safety

## API

Verify:

* endpoint
* request
* response
* status code
* authentication
* documentation

## Tests

Verify:

* relevant tests executed
* results accurately reported
* regression coverage where applicable

## Git

Inspect the final diff.

Verify only intended changes are present.

## Final response

Report exactly:

### Changed

What was actually changed.

### Verified

What was actually verified.

### Tests

Commands actually executed and their actual results.

### Assumptions

Only assumptions that were necessary.

### Not Verified

Anything that could not be verified.

### Remaining Risks

Known technical, security, performance, or compatibility risks.

Never claim:

"Production ready"

unless production readiness has actually been evaluated and verified.

Never claim:

"All tests passed"

unless all relevant tests were actually executed.

Never claim:

"Fixed"

unless the original problem was reproduced or otherwise verified and the fix was validated.
