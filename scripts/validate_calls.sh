#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"

xh GET "$BASE_URL/items"

xh GET "$BASE_URL/items/compare?ids=phone-1&ids=phone-2&fields=name&fields=price&fields=description&fields=rating&fields=specs.memory"

xh GET "$BASE_URL/items/compare?ids=phone-1&fields=name" || true

xh GET "$BASE_URL/items/compare?ids=phone-1&ids=phone-2" || true

xh GET "$BASE_URL/items/compare?ids=phone-1&ids=phone-2&fields=specs." || true

xh GET "$BASE_URL/items/compare?ids=phone-1&ids=missing-1&fields=name" || true
