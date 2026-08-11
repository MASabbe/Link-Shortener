---
trigger: always_on
---

Codebase Inspection Rules
Inspect before modify

Before modifying an existing feature:

Locate relevant files.
Read the implementation.
Search references.
Identify callers.
Identify dependencies.
Identify tests.
Identify configuration.
Identify database interactions.
Understand the execution flow.

Never modify code based only on:

filename
directory name
function name
previous assumptions
task description
Search before create

Before creating:

file
function
interface
struct
middleware
repository
service
utility
endpoint
migration
configuration

Search the repository first.

Prevent:

duplicate implementations
duplicate utilities
duplicate interfaces
conflicting abstractions

Reuse existing functionality when appropriate.

Existing implementation

Never claim:

"The project already does X"

unless X has been verified.

Deletion

Never delete code simply because it appears unused.

Before deleting, search for:

references
imports
routes
configuration
dependency injection
tests
reflection usage

If usage cannot be confidently determined, do not delete it.

Dependency inspection

Before using a dependency:

Check dependency configuration.
Verify whether it already exists.
Verify its version.
Verify the API supported by that version.

Do not rely on memory for version-specific APIs.
