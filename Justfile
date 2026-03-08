set dotenv-load := true

db-path := env_var_or_default("DB_PATH", "data/items.db")
sqlite := env_var_or_default("SQLITE", "sqlite3")

default:
    @just --list

db-init:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p data
    {{sqlite}} {{db-path}} < db/schema.sql
    {{sqlite}} {{db-path}} < db/seed.sql
    echo "database ready at {{db-path}}"

sqlc:
    go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate

build:
    go build -o bin/meli-desafio .

test:
    go test -v ./...

lint:
    go vet ./...

run:
    go run .

docker-build:
    podman compose build --no-cache

docker-up:
    podman compose up -d

docker-down:
    podman compose down

docker-logs:
    podman compose logs -f

validate:
    ./scripts/validate_calls.sh

clean:
    rm -rf bin/
    rm -f {{db-path}}
