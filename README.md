# golang-rest-api-template

[![license](https://img.shields.io/badge/license-MIT-green)](https://raw.githubusercontent.com/araujo88/golang-rest-api-template/main/LICENSE)
[![build](https://github.com/araujo88/golang-rest-api-template/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/araujo88/golang-rest-api-template/actions/workflows/ci.yml)

## Overview

This repository provides a template for building a RESTful API using Go with features like JWT Authentication, rate limiting, Swagger documentation, and database operations using GORM. The application uses the Gin Gonic web framework and is containerized using Docker.

## Features

- RESTful API endpoints for CRUD operations.
- JWT Authentication.
- Rate Limiting.
- Swagger Documentation.
- PostgreSQL database integration using GORM.
- Redis cache (book list invalidation bumps a generation counter; no Redis KEYS on the keyspace).
- MongoDB for logging storage.
- Dockerized application for easy setup and deployment.

## Folder structure

```
golang-rest-api-template/
├── .github
│  ├── dependabot.yml
│  ├── pull_request_template.md
│  └── workflows
│     └── ci.yml
├── cmd
│  └── server
│     └── main.go
├── docker-compose.yml
├── Dockerfile
├── .dockerignore
├── .env.example
├── .golangci.yml
├── docs
│  ├── docs.go
│  ├── swagger.json
│  └── swagger.yaml
├── go.mod
├── go.sum
├── LICENSE
├── Makefile
├── pkg
│  ├── api
│  │  ├── books.go
│  │  ├── books_test.go
│  │  ├── book_routes_auth_test.go
│  │  ├── main_test.go
│  │  ├── probes.go
│  │  ├── probes_test.go
│  │  ├── router.go
│  │  ├── router_trusted_proxies_test.go
│  │  ├── user.go
│  │  └── user_test.go
│  ├── auth
│  │  ├── auth.go
│  │  └── auth_test.go
│  ├── cache
│  │  ├── cache.go
│  │  ├── cache_mock.go
│  │  ├── cache_test.go
│  │  └── redis_env_test.go
│  ├── database
│  │  ├── db.go
│  │  ├── db_test.go
│  │  ├── doc.go
│  │  ├── mongo.go
│  │  └── mongo_test.go
│  ├── middleware
│  │  ├── api_key.go
│  │  ├── api_key_test.go
│  │  ├── jwt_auth.go
│  │  ├── jwt_auth_test.go
│  │  ├── cors.go
│  │  ├── logger.go
│  │  ├── max_body.go
│  │  ├── max_body_test.go
│  │  ├── rate_limit.go
│  │  ├── request_id.go
│  │  ├── request_id_test.go
│  │  ├── security.go
│  │  └── xss.go
│  └── models
│     ├── book.go
│     ├── user.go
│     └── user_test.go
├── README.md
├── scripts
│  └── generate_key.go
├── tests
│  ├── e2e.py
│  └── requirements.txt
└── vendor
```

## Getting Started

### Prerequisites

- Go 1.25.10 or newer (see `go.mod`; aligns CI and Docker with `govulncheck` / patched stdlib)
- Docker
- Docker Compose

### Installation

1. Clone the repository

```bash
git clone https://github.com/araujo88/golang-rest-api-template
```

2. Navigate to the directory

```bash
cd golang-rest-api-template
```

3. Copy [`.env.example`](./.env.example) to `.env` and set secrets (at least `JWT_SECRET_KEY` and `API_SECRET_KEY`, each **32 bytes or longer**; use `go run ./scripts/generate_key.go` twice). Docker Compose reads this file for `${JWT_SECRET_KEY}` and `${API_SECRET_KEY}` interpolation.

4. Build and run the Docker containers

```bash
make up
```

Please refer to the [Makefile](./Makefile) if you need to build in the local environment. The `run-local` target also requires a populated `.env` for those two variables.

### Environment Variables

Copy [`.env.example`](./.env.example) to `.env`, adjust values for your environment, and load them into the process environment (for example `set -a && . ./.env && set +a` in Bash, or `docker compose --env-file .env up` so Compose picks up substitutions). **Do not commit `.env`.**

Names below match `os.Getenv` usage in this repository:

| Variable | Purpose |
| -------- | ------- |
| `POSTGRES_HOST` | PostgreSQL hostname (e.g. `localhost` locally, service name in Compose) |
| `POSTGRES_DB` | Database name |
| `POSTGRES_USER` | Database user |
| `POSTGRES_PASSWORD` | Database password |
| `POSTGRES_PORT` | PostgreSQL port |
| `REDIS_ADDR` | Optional full `host:port` for Redis; when set, overrides `REDIS_HOST` / `REDIS_PORT` (`pkg/cache/cache.go`) |
| `REDIS_HOST` | Redis hostname when `REDIS_ADDR` is unset (default `127.0.0.1`) |
| `REDIS_PORT` | Redis TCP port when `REDIS_ADDR` is unset (default `6379`) |
| `REDIS_PASSWORD` | Redis `AUTH` password (optional) |
| `REDIS_USERNAME` | Redis ACL username (optional; Redis 6+) |
| `REDIS_DB` | Logical database index (default `0`) |
| `REDIS_TLS` | Set `true` / `1` / `yes` / `on` to use TLS (`MinVersion` TLS 1.2) |
| `REDIS_TLS_INSECURE` | Set `true` / `1` / `yes` / `on` to skip server certificate verification (**never in production**) |
| `REDIS_DIAL_TIMEOUT` | Dial timeout (Go duration, default `5s`) |
| `REDIS_READ_TIMEOUT` | Read timeout (default `3s`) |
| `REDIS_WRITE_TIMEOUT` | Write timeout (default `3s`) |
| `JWT_SECRET_KEY` | Secret for signing JWTs (`pkg/auth/auth.go`) |
| `BCRYPT_COST` | Optional bcrypt work factor for **new** password hashes (integer `10`–`31`; default **`12`**, was 14). Values below `10` clamp to `10` with a log line. See [#128](https://github.com/LAA-Software-Engineering/golang-rest-api-template/issues/128). |
| `API_SECRET_KEY` | Secret compared to the `X-API-Key` header (`pkg/middleware/api_key.go`) |
| `GIN_MODE` | Standard Gin variable: `debug` (default if unset), `release` (enables Security + XSS middleware in `pkg/api/router.go`), or `test` |
| `GIN_TRUSTED_PROXIES` | Optional comma-separated CIDRs trusted for `X-Forwarded-For` / `ClientIP` (`pkg/api/router.go`). If unset, only the direct peer address is used. |
| `REQUEST_MAX_BODY_BYTES` | Optional cap on JSON/body bytes for `POST`/`PUT`/`PATCH` (default `1048576`, i.e. 1 MiB; `pkg/middleware/max_body.go`). |
| `REQUEST_CONTEXT_TIMEOUT` | Optional per-request deadline for **`/api/v1/**` only** (Go duration, e.g. `60s`); default `60s`. Set to `0`, `off`, or `none` to disable (`pkg/middleware/request_timeout.go`). Probes and Swagger are outside this group. |

To generate URL-safe random values for `JWT_SECRET_KEY` and `API_SECRET_KEY`, run:

```bash
go run ./scripts/generate_key.go
```

`docker-compose.yml` does **not** embed JWT or API secrets; they must come from `.env` or your shell environment so keys are not committed to the repository. The Compose file sets **`GIN_MODE=release`** for the API service so production-style security headers apply; override in `.env` if you need `debug` locally. Service images use **pinned tags** (Postgres, Redis, Mongo), **published ports bind to `127.0.0.1`** for local dev, and Postgres data uses a **named volume** (`postgres_data`, same pattern as `mongo_data`). Remove volumes with `docker compose down -v` when you want a fresh database.

### API Documentation

The API is documented using Swagger and can be accessed at:

```
http://localhost:8001/swagger/index.html
```

## Usage

### Startup Dependency Checks

Before the HTTP server listens, the application runs a **two-stage unified dependency preflight** that validates both **configuration presence** and **TCP-level connectivity** for:

| Dependency | Config Variables Checked | Connection Test |
| ---------- | ------------------------ | --------------- |
| PostgreSQL | `POSTGRES_HOST`, `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_PORT` | `PingContext` via GORM / `database/sql` |
| Redis      | `REDIS_ADDR` or `REDIS_HOST` (+ optional `REDIS_PORT`) | `PING` via go-redis |
| MongoDB    | `MONGODB_URI` | `Ping` via mongo-driver |

The preflight runs in two distinct stages in `cmd/server/main.go`:

1. **Stage 1 — Config Validation** (before any connection is opened):
   - `database.LoadPostgresConfig()`, `cache.LoadRedisConfig()`, `database.LoadMongoConfig()` read environment variables into structured configs
   - `healthcheck.CheckAllConfigs()` validates that required fields are populated
   - Any failure aborts immediately with a clear list of missing variables — **no connection is attempted**

2. **Stage 2 — Connectivity Validation** (using the exact same configs from Stage 1):
   - The three clients are initialized with the validated configs
   - `healthcheck.CheckAllConnectivityWithTimeout(15s)` pings each service using the actual client instances
   - Any ping failure aborts startup

This design guarantees that **the configs used for validation are exactly the ones used for connections** — there is no risk of the check reading different env vars than the client initialization.

Sample log output when all pass:

```
=== Dependency Check Results ===
[PASS] PostgreSQL [config]: config OK (postgres://docker:***@localhost:5435/go_app_dev)
[PASS] Redis [config]: config OK (addr=localhost:6379)
[PASS] MongoDB [config]: config OK
=== End Dependency Check ===
=== Dependency Check Results ===
[PASS] PostgreSQL [connectivity]: connection OK
[PASS] Redis [connectivity]: connection OK
[PASS] MongoDB [connectivity]: connection OK
=== End Dependency Check ===
```

Sample log output when config validation fails:

```
=== Dependency Check Results ===
[FAIL] PostgreSQL [config]: missing required environment variables: POSTGRES_HOST, POSTGRES_DB
[PASS] Redis [config]: config OK (addr=localhost:6379)
[FAIL] MongoDB [config]: missing required environment variable: MONGODB_URI
=== End Dependency Check ===
*** Dependency Check Failed ***
  - PostgreSQL [config]: missing required environment variables: POSTGRES_HOST, POSTGRES_DB
  - MongoDB [config]: missing required environment variable: MONGODB_URI
*******************************
FATAL: startup aborted: dependency config check failed
```

Sample log output when connectivity check fails:

```
=== Dependency Check Results ===
[PASS] PostgreSQL [connectivity]: connection OK
[FAIL] Redis [connectivity]: ping failed: dial tcp [::1]:6379: connect: connection refused
[PASS] MongoDB [connectivity]: connection OK
=== End Dependency Check ===
*** Dependency Check Failed ***
  - Redis [connectivity]: ping failed: dial tcp [::1]:6379: connect: connection refused
*******************************
FATAL: startup aborted: dependency connectivity check failed
```

### Troubleshooting — Local Environment

When running locally (`go run ./cmd/server` or `make run-local`):

1. **Verify `.env` is loaded into the shell.** The app reads via `os.Getenv`, so you must export variables before starting the process:
   ```bash
   set -a && . ./.env && set +a
   go run ./cmd/server
   ```

2. **PostgreSQL not reachable:**
   ```bash
   pg_isready -h localhost -p 5435 -U docker -d go_app_dev
   # or
   PGPASSWORD=password psql -h localhost -p 5435 -U docker -d go_app_dev -c 'SELECT 1'
   ```

3. **Redis not reachable:**
   ```bash
   redis-cli -h localhost -p 6379 ping
   ```

4. **MongoDB not reachable:**
   ```bash
   mongosh --quiet --eval "db.runCommand({ ping: 1 }).ok"
   ```

5. **Check each variable's value** without leaking secrets:
   ```bash
   for v in POSTGRES_HOST POSTGRES_DB POSTGRES_USER POSTGRES_PORT REDIS_HOST REDIS_PORT MONGODB_URI; do
     echo "$v = ${!v:-(unset)}"
   done
   ```

### Troubleshooting — Docker Compose Environment

When running with `docker compose up` or `make up`:

1. **Check container logs** for the dependency preflight table:
   ```bash
   docker compose logs backend
   ```

2. **Verify dependency containers are healthy:**
   ```bash
   docker compose ps
   # All three (db, redis, mongo) should show "healthy"
   ```

3. **Shell into a dependency container** to confirm it's listening:
   ```bash
   # PostgreSQL
   docker compose exec db pg_isready -U docker -d go_app_dev -p 5435

   # Redis
   docker compose exec redis redis-cli ping

   # MongoDB
   docker compose exec mongo mongosh --quiet --eval "db.runCommand({ ping: 1 }).ok"
   ```

4. **Check inter-container DNS** from the backend container:
   ```bash
   docker compose exec backend getent hosts dockerPostgres
   docker compose exec backend getent hosts redis
   docker compose exec backend getent hosts mongo
   ```

5. **Test TCP connectivity** from the backend container:
   ```bash
   # The image may not have nc; use the Go binary's healthcheck or exec a shell:
   docker compose exec backend /bin/sh -c 'echo > /dev/tcp/dockerPostgres/5435 && echo pg-ok'
   docker compose exec backend /bin/sh -c 'echo > /dev/tcp/redis/6379 && echo redis-ok'
   docker compose exec backend /bin/sh -c 'echo > /dev/tcp/mongo/27017 && echo mongo-ok'
   ```

### Endpoints

- `GET /livez`: Liveness probe (process up; no dependency checks; no `X-API-Key`).
- `GET /readyz`: Readiness probe (checks Postgres, Redis, Mongo; **503** if a dependency fails; no `X-API-Key`). Docker image `HEALTHCHECK` uses **`/livez`** so the container stays alive while dependencies recover.
- `GET /api/v1/`: Health check (no `X-API-Key`; lightweight app-level ping).
- `GET /api/v1/books`: Get all books.
- `GET /api/v1/books/:id`: Get a single book by ID.
- `POST /api/v1/books`: Create a new book.
- `PUT /api/v1/books/:id`: Replace a book's title and author (both fields required in the JSON body).
- `PATCH /api/v1/books/:id`: Partially update a book (send only the fields to change; at least one of `title` or `author` is required).
- `DELETE /api/v1/books/:id`: Delete a book.
- `POST /api/v1/login`: Login.
- `POST /api/v1/register`: Register a new user.
- `GET /swagger/*`: Swagger UI (no `X-API-Key`).

### JSON responses

Successful `/api/v1` JSON responses use a single envelope: **`{"data": ...}`** (implemented in `pkg/httpresp`). Examples: `GET /api/v1/` returns `{"data":"ok"}`; book list and book CRUD return the resource or collection inside `data`; `POST /api/v1/login` returns `{"data":{"token":"<jwt>"}}`; `POST /api/v1/register` returns `{"data":{"message":"Registration successful"}}`.

Error responses use **`{"error":"..."}`** (`pkg/httperr`). RFC 7807-style problem details are not used yet.

### Authentication

Under **`/api/v1`**, every route **except** `GET /api/v1/` (health) requires the **`X-API-Key`** header matching **`API_SECRET_KEY`** (service-to-service gate).

Book **mutations** (`POST`, `PUT`, `PATCH`, and `DELETE` on `/api/v1/books` and `/api/v1/books/:id`) also require a valid user JWT in `Authorization: Bearer <token>` (obtain a token from `POST /api/v1/login`; the JWT string is at **`data.token`** in the JSON body). Book **reads** (`GET` list and `GET` by id) require the API key only.

```bash
curl -H "X-API-Key: <YOUR_API_KEY>" http://localhost:8001/api/v1/books
```

```bash
curl -X POST \
  -H "X-API-Key: <YOUR_API_KEY>" \
  -H "Authorization: Bearer <YOUR_JWT>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Example","author":"Author"}' \
  http://localhost:8001/api/v1/books
```

## Contributing

Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

## End-to-End (E2E) Tests

This project contains end-to-end (E2E) tests to verify the functionality of the API. The tests are written in Python using the `pytest` framework.

### Prerequisites

Before running the tests, ensure you have the following:

- Python 3.x installed
- `pip` (Python package manager)
- The API service running locally or on a staging server
- API key available

### Setup

#### 1. Create a virtual environment (optional but recommended):

```bash
python -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
```

#### 2. Install dependencies:

```bash
pip install -r tests/requirements.txt
```

#### 3. Set up the environment variables:

E2E tests read **`BASE_URL`** and **`API_KEY`** from the environment only (no baked-in defaults). `API_KEY` must match the value the API accepts in `X-API-Key` (for a Compose-backed local run, that is the same secret as `API_SECRET_KEY` in `.env`).

With a project-root `.env` (as used by Docker Compose), load it before pytest:

```bash
set -a && . ./.env && set +a
export BASE_URL=http://127.0.0.1:8001/api/v1
export API_KEY="$API_SECRET_KEY"
pytest -v tests/e2e.py
```

For a **staging** server, export the same variables with your deployment values.

#### 4. Run the tests:

After `BASE_URL` and `API_KEY` are set (see step 3):

```bash
pytest -v tests/e2e.py
```

### Test Structure

The tests will perform the following actions:

1. Register a new user, log in, and obtain a JWT from the login response (`data.token`).
2. Create a new book in the system.
3. Retrieve all books and verify the created book is present.
4. Retrieve a specific book by its ID.
5. Replace the book's title and author via `PUT`, and patch the title only via `PATCH`.
6. Delete the book and verify it is no longer accessible.

Each test includes assertions to ensure that the API behaves as expected.
