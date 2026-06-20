# Threat Model

## Scope

Gateway data plane: incoming HTTP requests, auth validation, proxy to upstream services, and observability exports.

## Top Threats and Mitigations

1. **Token forgery / replay**
   - Mitigation: HS256 signature validation, `exp`/`nbf` checks, route audience checks.
   - Residual risk: no centralized revocation list in this baseline.

2. **Upstream exhaustion (retry storms / traffic spikes)**
   - Mitigation: per-route rate limiting, retry guardrails for idempotent methods, circuit breaker.
   - Residual risk: in-memory limiter is per-instance and not globally coordinated.

3. **Header abuse and request smuggling vectors**
   - Mitigation: remove hop-by-hop headers before proxy forwarding.
   - Residual risk: advanced smuggling checks depend on external perimeter components.

4. **Config drift / bad reload causing outage**
   - Mitigation: startup validation and immutable runtime route snapshots.
   - Residual risk: dynamic config source is not yet implemented.

5. **Operational blind spots**
   - Mitigation: request logs, metrics endpoint, pprof endpoint support.
   - Residual risk: full distributed tracing backend integration is not enabled by default.
