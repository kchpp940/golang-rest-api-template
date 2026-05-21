SWAG_VERSION := v1.16.4
SWAG := $(or $(shell command -v swag 2>/dev/null),$(shell go env GOPATH)/bin/swag)

swagger-install:
	go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)

swagger-fmt:
	@if [ ! -x "$(SWAG)" ]; then \
		echo "swag not found; run 'make swagger-install' first"; exit 1; \
	fi
	$(SWAG) fmt -g ./cmd/server/main.go -d ./cmd,./pkg

swagger-gen:
	@if [ ! -x "$(SWAG)" ]; then \
		echo "swag not found; run 'make swagger-install' first"; exit 1; \
	fi
	$(SWAG) init -g ./cmd/server/main.go -o ./docs

swagger: swagger-fmt swagger-gen

swagger-check: swagger-gen
	@if ! git diff --quiet -- docs/; then \
		echo "docs/ is out of sync — run 'make swagger' and commit"; \
		git diff docs/; \
		exit 1; \
	fi
	@grep -q '"models\.' docs/swagger.json docs/swagger.yaml 2>/dev/null && { \
		echo "ERROR: docs/ still references models.* types — use contract.* DTOs in handler annotations"; \
		grep -n '"models\.' docs/swagger.json docs/swagger.yaml; \
		exit 1; \
	} || true
	@for field in owner_id created_at updated_at; do \
		if grep -q "\"$$field\"" docs/swagger.json docs/swagger.yaml 2>/dev/null; then \
			echo "ERROR: docs/ contains internal field '$$field' — remove from contract DTOs"; \
			grep -n "\"$$field\"" docs/swagger.json docs/swagger.yaml; \
			exit 1; \
		fi; \
	done

build-docker:
	docker compose build --no-cache

# Run API against local Docker DBs. Requires `.env` for secrets and DB settings (see .env.example).
# Only overrides service hostnames to localhost for containers started outside Compose.
# Optional: set GIN_MODE=release in `.env` for the same security middleware as Docker Compose.
run-local:
	docker start dockerPostgres
	docker start dockerRedis
	docker start dockerMongo
	test -f .env || { echo >&2 "Missing .env — copy .env.example to .env and set secrets (>=32 bytes each)."; exit 1; }
	set -euo pipefail; \
	set -a && . ./.env && set +a; \
	export REDIS_HOST=localhost POSTGRES_HOST=localhost; \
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
	# Legacy bind-mount dir (Compose now uses named volume postgres_data).
	rm -rf .dbdata
