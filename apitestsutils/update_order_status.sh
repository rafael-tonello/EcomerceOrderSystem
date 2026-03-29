#!/bin/bash

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
ORDER_ID="${1:-}"
NEXT_STATUS="${2:-processing}"

if [[ -z "${ORDER_ID}" ]]; then
  echo "Usage: $0 <order_id> [status]"
  echo "Status options: processing | shipped | delivered"
  echo "Example: $0 67d8f0130f5d5f12c9f4a0ba shipped"
  exit 1
fi

curl -sS -f -X PATCH "${BASE_URL}/orders/${ORDER_ID}/status" \
  -H "Content-Type: application/json" \
  -d "{\"status\":\"${NEXT_STATUS}\"}"

echo ""
