# Service Level Objectives

## Objective 1: Availability

- **SLI**: successful responses (`2xx`, `3xx`, and expected `4xx`) / total requests.
- **SLO**: 99.9% per 30-day window.
- **Alert**: page on 5-minute burn rate > 14x budget.

## Objective 2: Latency

- **SLI**: `p95` and `p99` request latency for data-plane routes.
- **SLO**: `p95 < 100ms`, `p99 < 250ms` under expected load.
- **Alert**: ticket if p95 breaches for 15 minutes, page if p99 breach exceeds 30 minutes.

## Objective 3: Auth Correctness

- **SLI**: unauthorized requests blocked and authorized requests passed.
- **SLO**: zero false-allow incidents per release.
- **Alert**: immediate page on suspicious auth bypass indicator.

## Error Budget Policy

- Freeze risky feature rollout when monthly error budget consumption exceeds 30%.
- Prioritize reliability backlog before new feature work.
