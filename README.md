# Item Comparison API

## Tech

- Go `1.26` (with `toolchain go1.26.0` in `go.mod`)
- Gin (`github.com/gin-gonic/gin`) for API routing/HTTP handling
- SQLite (`modernc.org/sqlite`)
- SQLC for typed SQL queries (`db/query.sql` -> `internal/repository`)
- Just for task automation

## Project Structure

- `main.go`: application bootstrap (router + dependency wiring)
- `internal/handlers`: HTTP handlers and route registration
- `internal/comparison`: compare field validation and projection
- `internal/model`: domain model (`Product`)
- `internal/service`: product (SQLite-backed implementation)
- `internal/repository`: SQLC generated database access layer

## Architecture

```text
Client
  -> Gin Router (main.go)
    -> Products Handler (internal/handlers)
      -> Product Service (internal/service)
        -> SQLC Repository (internal/repository)
          -> SQLite (data/items.db)
```

For `GET /items/compare`, the handler also uses `internal/comparison` to validate fields and project the response payload.

## Quick Start

### Prerequisites

- Go 1.26+
- SQLite 3
- [Just](https://github.com/casey/just)
- Docker (optional)

### Local Development

```bash
# Initialize database
just db-init

# Run server
just run
```

Server starts on `http://localhost:8080`.

### Docker

The container initializes the database automatically on first start. No manual `db-init` needed.

```bash
# Build and run
just docker-up

# View logs
just docker-logs

# Stop
just docker-down
```

## Commands

| Command | Description |
|---------|-------------|
| `just` | List all available commands |
| `just db-init` | Initialize SQLite database |
| `just run` | Run development server |
| `just test` | Run tests |
| `just lint` | Run linter |
| `just build` | Build binary |
| `just docker-up` | Start containers |
| `just docker-down` | Stop containers |
| `just validate` | Run API validation script |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `DB_PATH` | `data/items.db` | Database path |
| `DB_QUERY_TIMEOUT` | `5s` | Query timeout |
| `DB_MAX_OPEN_CONNS` | `1` | Max connections |
| `DB_CONN_MAX_LIFETIME` | `5m` | Connection lifetime |

## Endpoints

- `GET /health` - Health check
- `GET /items` - List all products
- `GET /items/compare` - Compare products

### Compare Endpoint

```bash
xh GET "http://localhost:8080/items/compare?ids=phone-1&ids=phone-2&fields=name&fields=price&fields=specs.memory"
```

Returns:

- `fields`: requested fields used to project each product
- `products`: selected products containing only requested fields (plus `id`)
- `missing`: requested IDs not found in the local inventory

### Product Fields

Top-level fields: `id`, `name`, `price`, `category`, `image`, `url`, `description`, `rating`

Spec fields: `specs.*` (e.g., `specs.memory`, `specs.color`)

## SQLC

Generate query code after editing `db/schema.sql` or `db/query.sql`:

```bash
just sqlc
```

## API Validation

Run the validation script:

```bash
just validate
```
