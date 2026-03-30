#!/bin/bash

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
ORDER_ID="${1:-}"

if [[ -z "${ORDER_ID}" ]]; then
  echo "Usage: $0 <order_id>"
  echo "Example: $0 67d8f0130f5d5f12c9f4a0ba"
  exit 1
fi

curl -sS -f -X GET "${BASE_URL}/orders/${ORDER_ID}"

echo ""
