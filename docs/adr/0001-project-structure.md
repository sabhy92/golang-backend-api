# ADR-0001: API Gateway Project Structure

## Status

Accepted

## Context

The project must teach production engineering while remaining approachable for a beginner Go developer.

We need clear package boundaries, testability, and operational hooks without over-engineering.

## Decision

- Use `cmd/gateway` for process composition and startup wiring.
- Keep domain logic in `internal/gateway`.
- Keep configuration and validation in `internal/config`.
- Keep telemetry utilities in `internal/observability`.
- Track reliability and architecture choices in `docs/`.

## Consequences

### Positive

- Encourages separation of concerns.
- Improves testability via interfaces and small components.
- Makes it easier to evolve subsystems independently.

### Negative

- Adds additional package plumbing for a small codebase.
- Requires discipline to avoid circular dependencies.
