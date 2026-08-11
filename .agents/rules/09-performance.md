---
trigger: always_on
---

# Performance Rules

## Measure first

Never optimize based only on assumptions.

Before performance optimization:

1. Establish baseline.
2. Measure.
3. Identify bottleneck.
4. Change implementation.
5. Measure again.

## No fabricated metrics

Never invent:

* RPS
* latency
* CPU usage
* memory usage
* cache hit rate
* throughput
* benchmark results

If not measured:

"Not measured."

## Database

Consider:

* query count
* indexes
* query plans
* connection pool
* unnecessary data retrieval

## Redis

Before using Redis, define:

* source of truth
* cache key
* TTL
* invalidation strategy
* cache miss behavior
* Redis failure behavior

## Go

Consider:

* unnecessary allocations
* goroutine leaks
* contention
* connection reuse
* serialization overhead

Use profiling when appropriate.

## High-performance paths

Avoid unnecessary:

* database calls
* Redis calls
* serialization
* logging
* middleware
* network requests

Do not sacrifice correctness for micro-optimizations.

## Scalability

Do not claim "horizontally scalable" merely because the application is stateless.

Consider:

* database bottlenecks
* connection pools
* shared state
* cache
* rate limiting
* background workers
* concurrency
