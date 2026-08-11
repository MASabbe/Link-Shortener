---
trigger: always_on
---

# Git and Change Management Rules

## Scope

Keep changes limited to the requested task.

Do not include unrelated:

* refactoring
* formatting
* dependency upgrades
* file moves
* renaming

## Git history

Never modify Git history unless explicitly instructed.

Do not:

* force push
* reset unrelated commits
* delete branches
* rewrite commits

## Final diff

Before completing a task:

Inspect the final diff.

Check:

* expected files only
* no accidental changes
* no debug code
* no secrets
* no temporary files
* no generated files that should not be committed

## Large diff

If the diff is unexpectedly large:

Stop and investigate.

Do not assume it is acceptable.

## Commit

If asked to create commits:

Use focused commits.

Commit messages should describe the actual change.

Do not claim changes that were not made.
