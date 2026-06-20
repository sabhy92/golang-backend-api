# Capstone Design Review Packet

## Problem Statement

Build a reliable API Gateway with strong observability and controlled failure behavior for upstream services.

## Non-Goals

- Full dynamic service discovery system.
- Multi-region control plane.
- Fully distributed global rate limiting in baseline implementation.

## Major Design Decisions

1. **Standard library first**
   - Chosen for learning clarity and low dependency surface.
   - Trade-off: fewer out-of-box advanced features.

2. **Immutable route snapshots**
   - Simplifies concurrency safety and race-free reads.
   - Trade-off: hot reload implementation requires full-snapshot swaps.

3. **In-memory resilience primitives**
   - Fast and easy to reason about.
   - Trade-off: state is per-instance; distributed coordination deferred.

4. **JSON structured logging + expvar metrics**
   - Minimal setup with immediate utility.
   - Trade-off: needs adapter layer for enterprise telemetry stacks.

## Rejected Alternatives

- Framework-heavy gateway stack from day one: rejected to maximize language/system understanding.
- Fail-open auth behavior: rejected due to security risk.
- Aggressive retries for all methods: rejected to avoid non-idempotent duplicate effects.

## Test Strategy

- Unit tests: auth validation, route matching, limiter, circuit breaker.
- Integration tests: server startup/shutdown construction and proxy behavior.
- Benchmarks: route lookup and middleware chain overhead.
- Race checks: `go test -race ./...`.

## Rollout Plan

1. Deploy canary with low traffic.
2. Validate SLO/alert stability.
3. Roll out gradually and monitor p95/p99 latency + error budget.
