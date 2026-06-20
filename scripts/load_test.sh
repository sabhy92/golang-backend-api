#!/usr/bin/env bash
set -euo pipefail

TARGET_URL="${1:-http://localhost:8080/api/users/1}"
CONCURRENCY="${2:-20}"
DURATION_SECONDS="${3:-20}"

echo "load testing $TARGET_URL with $CONCURRENCY workers for $DURATION_SECONDS seconds"

end=$((SECONDS + DURATION_SECONDS))
success=0
fail=0

while [ "$SECONDS" -lt "$end" ]; do
  for _ in $(seq 1 "$CONCURRENCY"); do
    (
      code=$(curl -s -o /dev/null -w "%{http_code}" "$TARGET_URL" || true)
      if [ "$code" -ge 200 ] && [ "$code" -lt 500 ]; then
        exit 0
      fi
      exit 1
    ) &
  done
  wait || true
  # shellcheck disable=SC2181
  if [ $? -eq 0 ]; then
    success=$((success + CONCURRENCY))
  else
    fail=$((fail + CONCURRENCY))
  fi
done

echo "approx success=$success fail=$fail"
