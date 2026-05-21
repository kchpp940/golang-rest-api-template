# Pin swag to the same version as Dockerfile (github.com/swaggo/swag/cmd/swag@v1.16.4).
setup:
	go install github.com/swaggo/swag/cmd/swag@v1.16.4
	swag init -g ./cmd/server/main.go -o ./docs

# Check environment configuration consistency across .env.example, docker-compose.yml,
# Makefile, and Go source code. Run this before commits or in CI.
check-env:
	bash scripts/check_env_consistency.sh

build-docker:
	docker compose build --no-cache

# Run API against local Docker DBs. Requires `.env` (see .env.example).
# Hostnames are overridden to localhost because the API runs on the host,
# while Postgres/Redis/Mongo run in Docker containers.
run-local:
	docker start dockerPostgres
	docker start dockerRedis
	docker start dockerMongo
	test -f .env || { echo >&2 "Missing .env — copy .env.example to .env and set secrets (>=32 bytes each)."; exit 1; }
	set -euo pipefail; \
	set -a && . ./.env && set +a; \
	export POSTGRES_HOST=localhost REDIS_HOST=localhost MONGODB_URI=mongodb://localhost:27017; \
	go run cmd/server/main.go

up:
	docker compose up

down:
	docker compose down

restart:
	docker compose restart

build:
	go build -v ./...

test:
	go test -v ./... -race -cover

test-cover:
	PKGS=$$(go list ./... | grep -vE '(^|/)(cmd/server|docs|scripts)$$'); \
	go test -race -coverprofile=coverage.out $$PKGS; \
	go tool cover -html=coverage.out -o coverage.html

clean:
	docker stop go-rest-api-template
	docker stop dockerPostgres
	docker rm go-rest-api-template
	docker rm dockerPostgres
	docker rm dockerRedis
	docker image rm golang-rest-api-template-backend
	rm -rf .dbdata
