#!/usr/bin/env bash
# Verify configuration consistency across Go code, .env.example, and README.
# 1. Variable names: os.Getenv usage matches .env.example
# 2. Default values: config.NewServerConfig() matches .env.example
# 3. Documented defaults: .env.example matches README table

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENV_EXAMPLE="${ROOT}/.env.example"
README="${ROOT}/README.md"
TMPDIR="$(mktemp -d)"
trap 'rm -rf "${TMPDIR}"' EXIT

ERRORS=0

log_error() {
  echo "  ❌ $1"
  ERRORS=$((ERRORS + 1))
}

log_ok() {
  echo "  ✅ $1"
}

# -----------------------------------------------------------------------------
# Phase 1: Variable name consistency (os.Getenv vs .env.example)
# -----------------------------------------------------------------------------
echo "=== Phase 1: Variable name consistency ==="
echo ""

ENV_VARS=$(grep -E '^[A-Z_][A-Z_0-9]*=' "${ENV_EXAMPLE}" | sed 's/=.*//' | sort -u)
GO_VARS=$(grep -r 'os.Getenv("' "${ROOT}/pkg" "${ROOT}/cmd" --include='*.go' 2>/dev/null \
  | grep -v '_test.go' \
  | grep -v 'vendor/' \
  | sed 's/.*os.Getenv("\([^"]*\)".*/\1/' \
  | sort -u)

echo "Variables in .env.example:"
echo "${ENV_VARS}" | sed 's/^/  /'
echo ""
echo "Variables read by Go code:"
echo "${GO_VARS}" | sed 's/^/  /'
echo ""

MISSING=0
while IFS= read -r var; do
  [ -z "$var" ] && continue
  if ! grep -q "^${var}=" "${ENV_EXAMPLE}"; then
    log_error "Missing from .env.example (used in code): ${var}"
    MISSING=1
  fi
done <<< "${GO_VARS}"

UNUSED=0
while IFS= read -r var; do
  [ -z "$var" ] && continue
  if ! echo "${GO_VARS}" | grep -q "^${var}$"; then
    log_error "Not used in Go code (documented): ${var}"
    UNUSED=1
  fi
done <<< "${ENV_VARS}"

if [ "${MISSING}" -eq 0 ] && [ "${UNUSED}" -eq 0 ]; then
  log_ok "Variable names in sync"
fi
echo ""

# -----------------------------------------------------------------------------
# Phase 2: Default value consistency (config.NewServerConfig() vs .env.example)
# -----------------------------------------------------------------------------
echo "=== Phase 2: Default value consistency (Go defaults ↔ .env.example) ==="
echo ""

# Export Go defaults to JSON
go run "${ROOT}/scripts/export_config_defaults.go" > "${TMPDIR}/go_defaults.json"
echo "Go defaults from config.NewServerConfig():"
sed 's/^/  /' "${TMPDIR}/go_defaults.json"
echo ""

# Extract values from .env.example
grep -E '^REQUEST_MAX_BODY_BYTES=' "${ENV_EXAMPLE}" | sed 's/^/  .env.example: /'
grep -E '^REQUEST_CONTEXT_TIMEOUT=' "${ENV_EXAMPLE}" | sed 's/^/  .env.example: /'
grep -E '^RATE_LIMIT=' "${ENV_EXAMPLE}" | sed 's/^/  .env.example: /'
grep -E '^RATE_BURST=' "${ENV_EXAMPLE}" | sed 's/^/  .env.example: /'
echo ""

# Helper to get value from JSON
get_json_val() {
  local key="$1"
  python3 -c "
import json
with open('${TMPDIR}/go_defaults.json') as f:
    d = json.load(f)
v = d.get('${key}', '')
if isinstance(v, bool):
    print('true' if v else 'false')
else:
    print(v)
"
}

# Helper to get value from .env.example
get_env_val() {
  local key="$1"
  grep -E "^${key}=" "${ENV_EXAMPLE}" | sed "s/^${key}=//"
}

# Compare numeric defaults
GO_BODY_BYTES=$(get_json_val "REQUEST_MAX_BODY_BYTES")
ENV_BODY_BYTES=$(get_env_val "REQUEST_MAX_BODY_BYTES")
if [ "${GO_BODY_BYTES}" = "${ENV_BODY_BYTES}" ]; then
  log_ok "REQUEST_MAX_BODY_BYTES: ${GO_BODY_BYTES}"
else
  log_error "REQUEST_MAX_BODY_BYTES mismatch: Go=${GO_BODY_BYTES}, .env.example=${ENV_BODY_BYTES}"
fi

GO_TIMEOUT=$(get_json_val "REQUEST_CONTEXT_TIMEOUT_GO")
ENV_TIMEOUT=$(get_env_val "REQUEST_CONTEXT_TIMEOUT")
# Normalize durations: 1m0s == 60s
normalize_duration() {
  local d="$1"
  if [ "$d" = "1m0s" ] || [ "$d" = "60s" ] || [ "$d" = "1m" ]; then
    echo "60s"
  else
    echo "$d"
  fi
}
GO_TIMEOUT_NORM=$(normalize_duration "${GO_TIMEOUT}")
ENV_TIMEOUT_NORM=$(normalize_duration "${ENV_TIMEOUT}")
if [ "${GO_TIMEOUT_NORM}" = "${ENV_TIMEOUT_NORM}" ]; then
  log_ok "REQUEST_CONTEXT_TIMEOUT: ${ENV_TIMEOUT}"
else
  log_error "REQUEST_CONTEXT_TIMEOUT mismatch: Go=${GO_TIMEOUT}, .env.example=${ENV_TIMEOUT}"
fi

GO_BURST=$(get_json_val "RATE_BURST")
ENV_BURST=$(get_env_val "RATE_BURST")
if [ "${GO_BURST}" = "${ENV_BURST}" ]; then
  log_ok "RATE_BURST: ${GO_BURST}"
else
  log_error "RATE_BURST mismatch: Go=${GO_BURST}, .env.example=${ENV_BURST}"
fi

GO_RATE=$(get_json_val "RATE_LIMIT_GO")
ENV_RATE=$(get_env_val "RATE_LIMIT")
if [ "${GO_RATE}" = "${ENV_RATE}" ]; then
  log_ok "RATE_LIMIT: ${GO_RATE}"
else
  log_error "RATE_LIMIT mismatch: Go=${GO_RATE}, .env.example=${ENV_RATE}"
fi

echo ""

# -----------------------------------------------------------------------------
# Phase 3: Documented default consistency (.env.example ↔ README)
# -----------------------------------------------------------------------------
echo "=== Phase 3: Documented default consistency (.env.example ↔ README) ==="
echo ""

# Extract defaults from README table
read_readme_default() {
  local var="$1"
  grep -F "\`${var}\`" "${README}" | head -1 | sed 's/.*| //'
}

echo "README defaults:"
for var in REQUEST_MAX_BODY_BYTES REQUEST_CONTEXT_TIMEOUT RATE_LIMIT RATE_BURST \
           ENABLE_SECURITY ENABLE_CORS ENABLE_XSS ENABLE_REQUEST_ID \
           ENABLE_LOGGING ENABLE_API_KEY_AUTH ENABLE_JWT_AUTH; do
  desc=$(read_readme_default "${var}")
  echo "  ${var}: ${desc}"
done
echo ""

# Check README documents the correct defaults
check_readme() {
  local var="$1"
  local expected_pattern="$2"
  local desc
  desc=$(read_readme_default "${var}")
  if echo "${desc}" | grep -qF "${expected_pattern}"; then
    log_ok "${var}: README documents correct default"
  else
    log_error "${var}: README mismatch, expected '${expected_pattern}', got '${desc}'"
  fi
}

check_readme "REQUEST_MAX_BODY_BYTES" "1048576"
check_readme "REQUEST_CONTEXT_TIMEOUT" "60s"
check_readme "RATE_LIMIT" "1m"
check_readme "RATE_BURST" "60"

echo ""

# -----------------------------------------------------------------------------
# Phase 4: Boolean toggle defaults
# -----------------------------------------------------------------------------
echo "=== Phase 4: Boolean toggle defaults ==="
echo ""

check_bool_default() {
  local var="$1"
  local expected="$2"
  local actual
  actual=$(get_json_val "${var}")
  if [ "${actual}" = "${expected}" ]; then
    log_ok "${var}: default=${expected}"
  else
    log_error "${var}: expected=${expected}, actual=${actual}"
  fi

  # Check .env.example documents correct default
  # Look for the comment line describing this variable (e.g. "# Security headers (default=true, ...)")
  if grep -q "default=${expected}" "${ENV_EXAMPLE}" 2>/dev/null; then
    log_ok "  .env.example documents correct default for ${var}"
  else
    log_error "  .env.example should document default=${expected} for ${var}"
  fi
}

check_bool_default "ENABLE_SECURITY" "true"
check_bool_default "ENABLE_CORS" "true"
check_bool_default "ENABLE_XSS" "true"
check_bool_default "ENABLE_REQUEST_ID" "true"
check_bool_default "ENABLE_LOGGING" "true"
check_bool_default "ENABLE_API_KEY_AUTH" "true"
check_bool_default "ENABLE_JWT_AUTH" "true"

echo ""

# -----------------------------------------------------------------------------
# Final result
# -----------------------------------------------------------------------------
if [ "${ERRORS}" -eq 0 ]; then
  echo "✅ All configuration consistency checks passed!"
  echo "   - Variable names are in sync"
  echo "   - Go defaults match .env.example"
  echo "   - README documents correct defaults"
  exit 0
else
  echo "❌ ${ERRORS} configuration consistency issue(s) found!"
  echo "   Please sync config.NewServerConfig(), .env.example, and README.md."
  exit 1
fi
