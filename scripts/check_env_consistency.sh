#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

ENV_EXAMPLE="$PROJECT_DIR/.env.example"
DOCKER_COMPOSE="$PROJECT_DIR/docker-compose.yml"
MAKEFILE="$PROJECT_DIR/Makefile"
PKG_DIR="$PROJECT_DIR/pkg"
CMD_DIR="$PROJECT_DIR/cmd"

RED='\033[0;31m'
YELLOW='\033[1;33m'
GREEN='\033[0;32m'
NC='\033[0m'

errors=0
warnings=0

echo "=========================================="
echo "Environment Consistency Check"
echo "=========================================="
echo ""

if [ ! -f "$ENV_EXAMPLE" ]; then
    echo -e "${RED}ERROR: .env.example not found${NC}"
    exit 1
fi

echo "--- Step 1: Extract variables from .env.example ---"
env_example_vars=$(grep -oE '^#[[:space:]]*[A-Z_][A-Z0-9_]*=|^[A-Z_][A-Z0-9_]*=' "$ENV_EXAMPLE" | sed 's/^#[[:space:]]*//;s/=$//' | sort -u)
echo "Found $(echo "$env_example_vars" | wc -w) variables"

echo "--- Step 2: Extract variables from Go source (excluding tests) ---"
code_vars_direct=$(find "$PKG_DIR" "$CMD_DIR" -name "*.go" ! -name "*_test.go" -exec grep -ohE 'os\.Getenv\("[A-Z_][A-Z0-9_]*"\)' {} \; 2>/dev/null \
    | grep -oE '"[A-Z_][A-Z0-9_]*"' | tr -d '"' | sort -u)

code_vars_dynamic=$(find "$PKG_DIR" "$CMD_DIR" -name "*.go" ! -name "*_test.go" -exec grep -ohE '(envTruthy|durationFromEnv|getenvPositiveInt|getenvPositiveDuration)\("[A-Z_][A-Z0-9_]*"' {} \; 2>/dev/null \
    | grep -oE '"[A-Z_][A-Z0-9_]*"' | tr -d '"' | sort -u)

code_vars=$(echo -e "$code_vars_direct\n$code_vars_dynamic" | sort -u | grep -v '^$')
echo "Found $(echo "$code_vars" | wc -w) variables"

echo "--- Step 3: Extract variables from docker-compose.yml ---"
compose_vars=$(grep -oE '^[[:space:]]+[A-Z_][A-Z0-9_]*:' "$DOCKER_COMPOSE" | sed 's/^[[:space:]]*//;s/:$//' | sort -u)
echo "Found $(echo "$compose_vars" | wc -w) variables"

echo "--- Step 4: Extract variables from Makefile ---"
makefile_vars=$(grep -oE '(export|setenv)[[:space:]]+[A-Z_][A-Z0-9_]*' "$MAKEFILE" 2>/dev/null \
    | grep -oE '[A-Z_][A-Z0-9_]*' | sort -u)
echo "Found $(echo "$makefile_vars" | wc -w) variables"

echo ""
echo "--- Step 5: Check for code variables NOT in .env.example ---"
for var in $code_vars; do
    if ! echo "$env_example_vars" | grep -q "^${var}$"; then
        echo -e "  ${RED}MISSING: $var in code but not in .env.example${NC}"
        errors=$((errors + 1))
    fi
done

echo "--- Step 6: Check for compose variables NOT in .env.example ---"
for var in $compose_vars; do
    if ! echo "$env_example_vars" | grep -q "^${var}$"; then
        echo -e "  ${RED}MISSING: $var in docker-compose.yml but not in .env.example${NC}"
        errors=$((errors + 1))
    fi
done

echo "--- Step 7: Check for Makefile variables NOT in .env.example ---"
for var in $makefile_vars; do
    if ! echo "$env_example_vars" | grep -q "^${var}$"; then
        echo -e "  ${RED}MISSING: $var in Makefile but not in .env.example${NC}"
        errors=$((errors + 1))
    fi
done

echo "--- Step 8: Check for unused variables in .env.example ---"
for var in $env_example_vars; do
    found_in_code=false
    found_in_compose=false
    echo "$code_vars" | grep -q "^${var}$" && found_in_code=true
    echo "$compose_vars" | grep -q "^${var}$" && found_in_compose=true
    if [ "$found_in_code" = false ] && [ "$found_in_compose" = false ]; then
        echo -e "  ${YELLOW}UNUSED: $var in .env.example but not used${NC}"
        warnings=$((warnings + 1))
    fi
done

echo "--- Step 9: Check default value consistency ---"
tmp_env=$(mktemp)
tmp_compose=$(mktemp)
tmp_make=$(mktemp)
trap 'rm -f "$tmp_env" "$tmp_compose" "$tmp_make"' EXIT

grep -oE '^[A-Z_][A-Z0-9_]*=[^#]*' "$ENV_EXAMPLE" | sed 's/[[:space:]]*$//' > "$tmp_env"

grep -oE '^[[:space:]]+[A-Z_][A-Z0-9_]*:[[:space:]]+[^[:space:]].*$' "$DOCKER_COMPOSE" \
    | sed 's/^[[:space:]]*//;s/:[[:space:]]*/=/' \
    | grep -E '^[A-Z_][A-Z0-9_]*=.+' > "$tmp_compose" || true

grep -oE '(export|setenv)[[:space:]]+[A-Z_][A-Z0-9_]*=[^[:space:]]+' "$MAKEFILE" 2>/dev/null \
    | sed 's/^export[[:space:]]*//;s/^setenv[[:space:]]*//' \
    | grep -E '^[A-Z_][A-Z0-9_]*=.+' > "$tmp_make" || true

EXPECTED_DRIFTS="POSTGRES_HOST:localhost:dockerPostgres REDIS_HOST:localhost:redis MONGODB_URI:mongodb://localhost:27017:mongodb://mongo:27017"

while IFS='=' read -r var value; do
    [ -z "$var" ] && continue
    compose_val=$(grep "^${var}=" "$tmp_compose" 2>/dev/null | head -1 | cut -d= -f2-)
    if [ -n "$compose_val" ] && [ "$compose_val" != "$value" ]; then
        expected=false
        for drift in $EXPECTED_DRIFTS; do
            d_var=$(echo "$drift" | cut -d: -f1)
            d_env=$(echo "$drift" | cut -d: -f2)
            d_compose=$(echo "$drift" | cut -d: -f3)
            if [ "$var" = "$d_var" ] && [ "$value" = "$d_env" ] && [ "$compose_val" = "$d_compose" ]; then
                expected=true
                break
            fi
        done
        if [ "$expected" = false ]; then
            echo -e "  ${YELLOW}DRIFT: $var: .env.example=$value vs docker-compose=$compose_val${NC}"
            warnings=$((warnings + 1))
        fi
    fi
    make_val=$(grep "^${var}=" "$tmp_make" 2>/dev/null | head -1 | cut -d= -f2-)
    if [ -n "$make_val" ] && [ "$make_val" != "$value" ]; then
        echo -e "  ${YELLOW}DRIFT: $var: .env.example=$value vs Makefile=$make_val${NC}"
        warnings=$((warnings + 1))
    fi
done < "$tmp_env"

echo ""
echo "=========================================="
echo "Summary"
echo "=========================================="
echo -e "Errors:   ${RED}$errors${NC}"
echo -e "Warnings: ${YELLOW}$warnings${NC}"
echo ""

if [ "$errors" -gt 0 ]; then
    echo -e "${RED}FAILED: $errors configuration error(s) found${NC}"
    exit 1
elif [ "$warnings" -gt 0 ]; then
    echo -e "${YELLOW}WARNING: $warnings warning(s) found${NC}"
    exit 0
else
    echo -e "${GREEN}PASSED: Configuration is consistent${NC}"
    exit 0
fi
