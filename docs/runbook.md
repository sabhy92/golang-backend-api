# API Gateway Runbook

## Quick Checks

1. Check process health:
   - `GET /healthz`
   - `GET /readyz`
2. Review request errors from logs and `gateway_requests_5xx_total`.
3. Inspect pprof if latency spikes: `/debug/pprof/profile`.

## Top Incident Procedures

### 1) Upstream outage

- Symptoms: rising `502/503`, circuit open responses.
- Action:
  - Verify upstream availability separately.
  - Reduce retries and tighten timeout if retries amplify load.
  - Use route-level traffic shedding if available.

### 2) Auth outage

- Symptoms: widespread `401/403`.
- Action:
  - Validate key material/secret rotation.
  - Check clock skew in host.
  - Confirm route audience config.

### 3) Rate limit false positives

- Symptoms: high `429` for healthy clients.
- Action:
  - Validate limiter key selection (`X-Forwarded-For` chain correctness).
  - Tune `rps` and `burst`.
  - Consider route-specific overrides.

### 4) Latency regression

- Symptoms: p95/p99 SLO breach.
- Action:
  - Capture CPU and heap profiles.
  - Check connection reuse and upstream timeout behavior.
  - Review recent middleware additions.

### 5) Crash / panic

- Symptoms: process restarts.
- Action:
  - Search logs for `panic recovered` and stack trace.
  - Add test coverage for failing path.
  - Roll back release if crash loop persists.

## Rollback Steps

1. Re-deploy prior known-good image.
2. Verify `/readyz` and traffic recovery.
3. Annotate incident timeline and root-cause summary.
