---
trigger: always_on
---

# Database Rules

## Schema verification

Before writing database code, verify:

* table
* columns
* types
* nullable behavior
* primary keys
* foreign keys
* unique constraints
* indexes
* migrations

Never invent schema details.

## PostgreSQL

Use PostgreSQL as the source of truth unless explicitly specified otherwise.

Use database constraints for important invariants.

Examples:

* UNIQUE
* NOT NULL
* FOREIGN KEY
* CHECK constraints where appropriate

Do not rely exclusively on application-level validation.

## Queries

Use parameterized queries.

Never construct SQL by concatenating untrusted input.

Select only required columns where practical.

Avoid unnecessary queries.

## Transactions

Use transactions when multiple database operations must succeed or fail together.

Do not introduce transactions unnecessarily.

## Migrations

Every schema change must have a reproducible migration.

Do not manually modify production schema without an appropriate migration.

## Destructive operations

Never execute without explicit authorization:

* DROP TABLE
* DROP COLUMN
* TRUNCATE
* mass DELETE
* destructive UPDATE

Before destructive changes, explain:

* affected data
* risk
* rollback strategy

## Performance

For performance-sensitive queries:

* inspect indexes
* inspect query plans
* use EXPLAIN/EXPLAIN ANALYZE when appropriate
* measure before optimizing

Never claim a query is optimized without evidence.
