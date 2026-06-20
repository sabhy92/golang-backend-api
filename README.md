# Go API Gateway (Production-Grade Learning Project)

This repository is a hands-on curriculum project for building a production-grade API Gateway in Go from scratch.

You are expected to write and modify code intentionally, document design decisions, and validate behavior with tests and benchmarks.

## Project Goals

- Build a robust API Gateway with routing, reverse proxying, middleware, auth, resilience, and rate limiting.
- Practice production engineering: observability, profiling, failure handling, deployment, runbooks, and SLOs.
- Learn by building in incremental milestones, not by copying generated code.

## Repository Layout

- `cmd/gateway`: executable entrypoint.
- `internal/config`: config schema, validation, loading.
- `internal/gateway`: core gateway components.
- `internal/observability`: metrics and tracing hooks.
- `docs`: ADRs, threat model, SLOs, runbook, design review notes.
- `deploy`: container and Kubernetes manifests.

## Quick Start

1. Create a config file:

```json
{
  "server": {
    "listen_addr": ":8080",
    "read_timeout_ms": 5000,
    "write_timeout_ms": 10000,
    "idle_timeout_ms": 30000,
    "shutdown_timeout_ms": 10000
  },
  "auth": {
    "enabled": false,
    "secrets": []
  },
  "routes": [
    {
      "id": "example-route",
      "path_prefix": "/api/",
      "upstream": "http://localhost:9090",
      "methods": ["GET", "POST"],
      "rate_limit_rps": 25,
      "rate_limit_burst": 50,
      "timeout_ms": 2000,
      "retries": 1,
      "circuit_breaker": {
        "failure_threshold": 5,
        "open_for_ms": 10000,
        "half_open_requests": 2
      }
    }
  ]
}
```

2. Run:

```bash
make test
CONFIG_PATH=./gateway.config.json make run
```

3. Check endpoints:
- `GET /healthz`
- `GET /readyz`
- `GET /metrics`
- `GET /debug/pprof/` (when pprof is enabled)

## Engineering Rules

- Do not merge changes without tests for modified behavior.
- Add ADR entries for architectural choices.
- Measure before optimizing (benchmarks + pprof).
- Prefer explicit failure modes and documented mitigations.

## Milestones

- Core proxy + routing + middleware
- Auth + resilience + rate limiting
- Observability + performance
- Deployment + runbook + capstone review
