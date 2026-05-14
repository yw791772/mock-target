#!/usr/bin/env bash
# Fails on the first call, passes on the second.
# Used to force a scanner-gate retry in demo scenarios.
COUNTER=/tmp/verify-once-fail-count

count=$(cat "$COUNTER" 2>/dev/null || echo 0)
echo $((count + 1)) > "$COUNTER"

if [[ $count -lt 1 ]]; then
  echo "mock scanner: finding still present (attempt $((count + 1)))" >&2
  exit 1
fi

echo "mock scanner: finding gone (attempt $((count + 1)))" >&2
exit 0
