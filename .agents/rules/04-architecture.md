---
trigger: always_on
---

# Architecture Rules

## Existing architecture

First identify the existing architecture.

Do not replace an existing architecture merely because another architecture is preferred.

Respect existing:

* module boundaries
* dependency direction
* package structure
* naming conventions
* design patterns

## New architecture

Do not introduce:

* microservices
* CQRS
* event sourcing
* message brokers
* service mesh
* dependency injection frameworks
* complex abstractions

unless:

1. Explicitly required, or
2. Already used, or
3. There is a documented technical reason.

## Feature-driven architecture

When the project uses feature-driven architecture:

Organize code around business capabilities.

Avoid creating global folders that contain unrelated implementations such as:

controllers/
services/
repositories/

unless that structure is already established.

## Clean Architecture

Maintain dependency direction:

Domain
→ Application/Use Case
→ Infrastructure/Delivery

Business logic must not depend directly on:

* Gin
* PostgreSQL driver
* Redis client
* HTTP framework
* external infrastructure

Infrastructure may depend on domain/application abstractions.

## Modular monolith

Prefer a modular monolith before introducing microservices.

A feature should have clear boundaries and should be independently understandable.

## Architectural changes

Before making a significant architectural change:

1. Explain the problem.
2. Explain the proposed solution.
3. Explain the impact.
4. Explain migration risks.

Do not silently restructure the project.
