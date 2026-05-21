#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$SCRIPT_DIR"
ENV_FILE="$PROJECT_ROOT/.env"
ENV_EXAMPLE="$PROJECT_ROOT/.env.example"
API_PORT=8001

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m'

print_header() {
    echo ""
    echo -e "${CYAN}${BOLD}============================================================${NC}"
    echo -e "${CYAN}${BOLD}  Go REST API Template - Example Launcher${NC}"
    echo -e "${CYAN}${BOLD}============================================================${NC}"
    echo ""
}

color_echo() {
    local color="$1"
    local text="$2"
    local bold="${3:-false}"
    local prefix=""
    if [[ "$bold" == "true" ]]; then
        prefix="${BOLD}"
    fi
    echo -e "${prefix}${!color}${text}${NC}"
}

check_go() {
    if command -v go &>/dev/null; then
        local version
        version=$(go version 2>&1)
        color_echo GREEN "   [OK] Go: $version"
        return 0
    else
        color_echo RED "   [MISSING] Go: not installed"
        color_echo YELLOW "      Install from https://go.dev/dl/ (Go 1.21+)"
        return 1
    fi
}

check_docker() {
    if command -v docker &>/dev/null; then
        local version
        version=$(docker --version 2>&1)
        color_echo GREEN "   [OK] Docker: $version"
        if docker info &>/dev/null 2>&1; then
            color_echo GREEN "   [OK] Docker daemon: running"
            return 0
        else
            color_echo RED "   [MISSING] Docker daemon: not running"
            color_echo YELLOW "      Start Docker Desktop or Docker daemon"
            return 1
        fi
    else
        color_echo RED "   [MISSING] Docker: not installed"
        color_echo YELLOW "      Install from https://docs.docker.com/get-docker/"
        return 1
    fi
}

check_docker_compose() {
    if docker compose version &>/dev/null 2>&1; then
        local version
        version=$(docker compose version 2>&1)
        color_echo GREEN "   [OK] Docker Compose: $version"
        return 0
    else
        color_echo RED "   [MISSING] Docker Compose: not available"
        color_echo YELLOW "      Docker Desktop includes Compose. Linux: install docker-compose-plugin"
        return 1
    fi
}

check_python() {
    if command -v python3 &>/dev/null; then
        local version
        version=$(python3 --version 2>&1)
        color_echo GREEN "   [OK] Python: $version"
        return 0
    elif command -v python &>/dev/null; then
        local version
        version=$(python --version 2>&1)
        color_echo GREEN "   [OK] Python: $version"
        return 0
    else
        color_echo RED "   [MISSING] Python: not installed"
        color_echo YELLOW "      Install from https://www.python.org/downloads/ (Python 3.9+)"
        return 1
    fi
}

check_pytest() {
    if python3 -m pytest --version &>/dev/null 2>&1 || python -m pytest --version &>/dev/null 2>&1; then
        local version
        version=$(python3 -m pytest --version 2>&1 | head -1)
        color_echo GREEN "   [OK] pytest: $version"
        return 0
    else
        color_echo RED "   [MISSING] pytest: not installed"
        color_echo YELLOW "      Install: pip install -r tests/requirements.txt"
        return 1
    fi
}

check_env_file() {
    if [[ -f "$ENV_FILE" ]]; then
        color_echo GREEN "   [OK] .env: exists"

        local missing_secrets=0
        for key in JWT_SECRET_KEY API_SECRET_KEY; do
            local value
            value=$(grep -E "^${key}=" "$ENV_FILE" 2>/dev/null | cut -d= -f2- || true)
            if [[ -z "$value" || "$value" == *"replace-me"* || "$value" == *"generate-with"* ]]; then
                color_echo YELLOW "   [WARN] ${key}: needs to be set (length >= 32 bytes)"
                missing_secrets=1
            else
                color_echo GREEN "   [OK] ${key}: configured"
            fi
        done

        if [[ "$missing_secrets" -eq 1 ]]; then
            color_echo YELLOW "      Generate: go run ./scripts/generate_key.go"
            return 1
        fi
        return 0
    else
        color_echo RED "   [MISSING] .env: not found"
        color_echo YELLOW "      Copy .env.example to .env and configure secrets:"
        color_echo CYAN "      cp .env.example .env"
        return 1
    fi
}

check_port() {
    local port="$1"
    if lsof -i ":$port" -sTCP:LISTEN &>/dev/null 2>&1 || nc -z 127.0.0.1 "$port" &>/dev/null 2>&1; then
        color_echo YELLOW "   [WARN] Port $port is already in use"
        color_echo YELLOW "      Stop the service using port $port or configure a different port"
        return 1
    else
        color_echo GREEN "   [OK] Port $port: available"
        return 0
    fi
}

check_container_running() {
    local name="$1"
    if docker ps --filter "name=$name" --format '{{.Names}}' 2>/dev/null | grep -q "$name"; then
        color_echo GREEN "   [OK] $name: running"
        return 0
    else
        color_echo YELLOW "   [WARN] $name: not running"
        color_echo YELLOW "      Run 'docker compose up -d' or use './run_example.sh compose'"
        return 1
    fi
}

check_docker_services() {
    local all_ok=0
    check_container_running "dockerPostgres" || all_ok=1
    check_container_running "dockerRedis" || all_ok=1
    check_container_running "dockerMongo" || all_ok=1
    return "$all_ok"
}

check_api_health() {
    local base_url="${1:-http://localhost:$API_PORT}"
    if curl -sf "${base_url}/health" &>/dev/null 2>&1; then
        color_echo GREEN "   [OK] API health check: passed ($base_url/health)"
        return 0
    else
        color_echo RED "   [FAIL] API health check: failed - no response from $base_url/health"
        color_echo YELLOW "      Start the API first: './run_example.sh compose' or './run_example.sh api'"
        return 1
    fi
}

list_examples() {
    print_header
    color_echo BLUE "Available examples:\n" true

    echo -e "  ${BOLD}${CYAN}1. [api]${NC}"
    echo -e "     Local API Server"
    echo -e "     Start API server with go run (requires PostgreSQL, Redis, MongoDB in Docker)"
    echo -e "     Port: $API_PORT"
    echo -e "     Dependencies: Go, .env, Docker containers (db/redis/mongo)"

    echo ""
    echo -e "  ${BOLD}${CYAN}2. [compose]${NC}"
    echo -e "     Docker Compose Full Stack"
    echo -e "     Start backend + databases + cache with Docker Compose (recommended)"
    echo -e "     Port: $API_PORT"
    echo -e "     Dependencies: Docker, Docker Compose, .env"

    echo ""
    echo -e "  ${BOLD}${CYAN}3. [e2e]${NC}"
    echo -e "     E2E Test Suite"
    echo -e "     Run pytest e2e tests (register, login, CRUD)"
    echo -e "     Requires running API server first"
    echo -e "     Dependencies: Python, pytest, requests, running API"

    echo ""
    color_echo YELLOW "Usage:" true
    color_echo CYAN "  List examples:   ./run_example.sh list"
    color_echo CYAN "  Start local API: ./run_example.sh api"
    color_echo CYAN "  Start Compose:   ./run_example.sh compose"
    color_echo CYAN "  Run E2E tests:   ./run_example.sh e2e"
    color_echo CYAN "  Check status:    ./run_example.sh status"
    color_echo CYAN "  Stop services:   ./run_example.sh down"
    echo ""
}

status_all() {
    print_header
    color_echo BLUE "Environment Status:\n" true

    color_echo BLUE "Toolchain:"
    check_go || true
    check_docker || true
    check_docker_compose || true
    check_python || true
    check_pytest || true

    echo ""
    color_echo BLUE "Configuration:"
    check_env_file || true

    echo ""
    color_echo BLUE "Port:"
    check_port "$API_PORT" || true

    echo ""
    color_echo BLUE "Docker Containers:"
    if command -v docker &>/dev/null && docker info &>/dev/null 2>&1; then
        check_docker_services || true
    else
        color_echo YELLOW "   [WARN] Docker not available, skipping container check"
    fi

    echo ""
    color_echo BLUE "API Status:"
    if check_api_health "http://localhost:$API_PORT"; then
        echo ""
        color_echo GREEN "API is running! Ready for e2e tests." true
    else
        echo ""
        color_echo YELLOW "API is not running. Start with:" true
        color_echo CYAN "  ./run_example.sh compose   (recommended, full stack)"
        color_echo CYAN "  ./run_example.sh api       (API only, needs Docker containers first)"
    fi

    echo ""
}

preflight_api() {
    local all_ok=0

    color_echo BLUE "Checking Go..."
    check_go || all_ok=1

    color_echo BLUE "Checking .env..."
    check_env_file || all_ok=1

    color_echo BLUE "Checking Docker containers..."
    if command -v docker &>/dev/null && docker info &>/dev/null 2>&1; then
        check_docker_services || {
            all_ok=1
            color_echo YELLOW "      Start containers: docker start dockerPostgres dockerRedis dockerMongo"
        }
    else
        color_echo RED "   [FAIL] Docker not available"
        all_ok=1
    fi

    color_echo BLUE "Checking port $API_PORT..."
    check_port "$API_PORT" || all_ok=1

    return "$all_ok"
}

run_api() {
    print_header
    color_echo BLUE "Starting Local API Server\n" true

    if ! preflight_api; then
        echo ""
        color_echo RED "[FAIL] Preflight checks failed. Resolve issues above." true
        echo ""
        color_echo YELLOW "Recommendation:" true
        color_echo CYAN "  ./run_example.sh compose   (full stack, auto-handles dependencies)"
        return 1
    fi

    echo ""
    color_echo GREEN "[OK] All checks passed! Starting API..." true
    color_echo CYAN "   URL: http://localhost:$API_PORT"
    color_echo CYAN "   Swagger: http://localhost:$API_PORT/swagger/index.html"
    color_echo YELLOW "   Press Ctrl+C to stop\n"

    set -a
    source "$ENV_FILE"
    set +a
    export REDIS_HOST=localhost POSTGRES_HOST=localhost

    cd "$PROJECT_ROOT"
    go run cmd/server/main.go
}

run_compose() {
    print_header
    color_echo BLUE "Starting Docker Compose Full Stack\n" true

    local all_ok=0

    color_echo BLUE "Checking Docker..."
    check_docker || all_ok=1
    check_docker_compose || all_ok=1

    color_echo BLUE "Checking .env..."
    check_env_file || all_ok=1

    color_echo BLUE "Checking port $API_PORT..."
    check_port "$API_PORT" || all_ok=1

    if [[ "$all_ok" -eq 1 ]]; then
        echo ""
        color_echo RED "[FAIL] Preflight checks failed. Resolve issues above." true
        return 1
    fi

    echo ""
    color_echo GREEN "[OK] All checks passed! Starting Docker Compose..." true
    color_echo CYAN "   URL: http://localhost:$API_PORT"
    color_echo CYAN "   Swagger: http://localhost:$API_PORT/swagger/index.html"
    color_echo YELLOW "   Press Ctrl+C to stop\n"

    cd "$PROJECT_ROOT"
    docker compose up --build
}

run_e2e() {
    print_header
    color_echo BLUE "Running E2E Tests\n" true

    local all_ok=0

    color_echo BLUE "Checking Python..."
    check_python || all_ok=1
    check_pytest || all_ok=1

    color_echo BLUE "Checking .env..."
    if [[ -f "$ENV_FILE" ]]; then
        color_echo GREEN "   [OK] .env: exists"
    else
        color_echo RED "   [MISSING] .env: not found"
        color_echo YELLOW "      Required for BASE_URL and API_KEY"
        all_ok=1
    fi

    local base_url
    base_url=$(grep -E "^BASE_URL=" "$ENV_FILE" 2>/dev/null | cut -d= -f2- || echo "")
    if [[ -z "$base_url" ]]; then
        color_echo YELLOW "   [WARN] BASE_URL not set, using http://localhost:$API_PORT"
        base_url="http://localhost:$API_PORT"
    fi

    local api_key
    api_key=$(grep -E "^API_SECRET_KEY=" "$ENV_FILE" 2>/dev/null | cut -d= -f2- || echo "")
    if [[ -z "$api_key" || "$api_key" == *"replace-me"* ]]; then
        color_echo RED "   [MISSING] API_SECRET_KEY: not configured"
        all_ok=1
    else
        color_echo GREEN "   [OK] API_SECRET_KEY: configured"
    fi

    color_echo BLUE "Checking API..."
    check_api_health "$base_url" || {
        all_ok=1
        color_echo YELLOW "      Start API first: ./run_example.sh compose"
    }

    if [[ "$all_ok" -eq 1 ]]; then
        echo ""
        color_echo RED "[FAIL] Preflight checks failed. Resolve issues above." true
        return 1
    fi

    echo ""
    color_echo GREEN "[OK] All checks passed! Running E2E tests...\n" true

    cd "$PROJECT_ROOT"
    set -a
    source "$ENV_FILE"
    set +a
    export BASE_URL="${BASE_URL:-http://localhost:$API_PORT}"
    export API_KEY="${API_SECRET_KEY}"

    python3 -m pytest tests/e2e.py -v
}

run_down() {
    print_header
    color_echo BLUE "Stopping Services\n" true

    cd "$PROJECT_ROOT"

    if docker compose ps --services 2>/dev/null | grep -q .; then
        color_echo CYAN "Stopping Docker Compose services..."
        docker compose down
    else
        color_echo YELLOW "Docker Compose not running"
    fi

    local stopped=0
    for container in dockerPostgres dockerRedis dockerMongo; do
        if docker ps --filter "name=$container" --format '{{.Names}}' 2>/dev/null | grep -q "$container"; then
            color_echo CYAN "   Stopping $container..."
            docker stop "$container" >/dev/null 2>&1
            stopped=1
        fi
    done

    if [[ "$stopped" -eq 1 ]]; then
        echo ""
        color_echo GREEN "[OK] All containers stopped" true
    else
        color_echo GREEN "[OK] No running containers to stop" true
    fi
    echo ""
}

case "${1:-list}" in
    list)
        list_examples
        ;;
    status)
        status_all
        ;;
    api)
        run_api
        ;;
    compose)
        run_compose
        ;;
    e2e)
        run_e2e
        ;;
    down)
        run_down
        ;;
    *)
        color_echo RED "Unknown command: $1"
        echo ""
        list_examples
        exit 1
        ;;
esac
