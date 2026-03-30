#!/bin/bash

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
CUSTOMER_ID="${1:-${CUSTOMER_ID:-customer-1}}"
SKU="${2:-${SKU:-sku-1}}"
ITEM_NAME="${3:-${ITEM_NAME:-item-1}}"
QUANTITY="${4:-${QUANTITY:-2}}"
UNIT_PRICE="${5:-${UNIT_PRICE:-10.5}}"

if [[ "${CUSTOMER_ID}" == "-h" || "${CUSTOMER_ID}" == "--help" ]]; then
  echo "Usage: $0 [customer_id] [sku] [item_name] [quantity] [unit_price]"
  echo "Example: $0 customer-123 sku-99 keyboard 1 350.00"
  exit 0
fi

curl -sS -f -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -d "{\"customer_id\":\"${CUSTOMER_ID}\",\"items\":[{\"sku\":\"${SKU}\",\"name\":\"${ITEM_NAME}\",\"quantity\":${QUANTITY},\"unit_price\":${UNIT_PRICE}}]}"

echo ""
