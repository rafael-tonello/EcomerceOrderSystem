#!/usr/bin/env bash

set -euo pipefail

THRESHOLD="${COVERAGE_THRESHOLD:-60}"
PROFILE_FILE="coverage.out"

# Coverage gate focuses on production packages under internal/, excluding cmd entrypoint.
go test ./internal/... -coverprofile="${PROFILE_FILE}" >/dev/null

TOTAL_LINE="$(go tool cover -func="${PROFILE_FILE}" | tail -n 1)"
TOTAL_PERCENT="$(echo "${TOTAL_LINE}" | awk '{print $3}' | tr -d '%')"

# awk handles floating point comparison portably.
awk -v total="${TOTAL_PERCENT}" -v threshold="${THRESHOLD}" 'BEGIN {
  if (total+0 < threshold+0) {
    printf("Coverage gate failed: %.1f%% < %.1f%%\n", total, threshold)
    exit 1
  }
  printf("Coverage gate passed: %.1f%% >= %.1f%%\n", total, threshold)
}'
