# Golang REST API Template

A starter template for building REST APIs in Go, structured around **Domain-Driven Design (DDD)** and a layered architecture. It wires everything together with dependency injection ([uber-go/fx](https://github.com/uber-go/fx)) so new domains can be added by following the same pattern as the included `user` domain, without touching bootstrap code.

The goal of this project is to serve as a clean, opinionated foundation for new Go REST services — sensible project layout, config management, structured logging, database access, and containerization already wired up — so you can start writing business logic on day one instead of scaffolding.

## Architecture

The codebase is organized into layers with a clear dependency direction (outer layers depend on inner ones, never the reverse):

```
cmd/server              Application entry point
internal/
  domain/               Enterprise business rules: entities, repository interfaces, services
  interfaces/http/      Delivery layer: HTTP handlers (Gin)
  infrastructure/       Implementation details: database access (Postgres/GORM)
  initializers/
    providers/          fx.Provide constructors (config, logger, router, server, repositories, services, handlers)
    invokers/           fx.Invoke functions (route registration, server startup)
  config/               Configuration loading and validation (Viper)
configs/                Environment-specific .env files
```

Each domain (e.g. `user`) defines its own `entity.go`, `repository.go` (interface), and `service.go` (business logic), which are implemented/consumed by the infrastructure and interface layers respectively.

## Tech Stack

- **[Gin](https://github.com/gin-gonic/gin)** — HTTP web framework
- **[uber-go/fx](https://github.com/uber-go/fx)** — dependency injection / application lifecycle
- **[GORM](https://gorm.io/)** + **[pgx](https://github.com/jackc/pgx)** — PostgreSQL ORM/driver
- **[Viper](https://github.com/spf13/viper)** — configuration management
- **[Zap](https://github.com/uber-go/zap)** — structured logging
- **[gin-contrib/cors](https://github.com/gin-contrib/cors)** — CORS middleware

## Getting Started

### Prerequisites

- Go 1.25+
- Docker & Docker Compose (for PostgreSQL, or to run the whole app in a container)

### Run locally

1. Start a PostgreSQL instance:
   ```bash
   docker compose up -d
   ```
2. Configure environment variables. Copy one of the files in `configs/` (e.g. `configs/local.env`) and fill in the database credentials:
   ```
   SERVICE_NAME=golang-restapi-template
   ENVIRONMENT=development
   PORT=:8080
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=postgres
   DB_NAME=restapi-template
   ```
3. Run the server:
   ```bash
   go run ./cmd/server
   ```

The API will be available at `http://localhost:8080`.

### Run with Docker

```bash
docker build -t restapi-template .
docker run -d --name restapi-template -p 8080:8080 restapi-template
```

See [docker-commands.md](docker-commands.md) for additional Docker commands (logs, stop, remove).

## API Endpoints

| Method | Path                | Description       |
|--------|---------------------|--------------------|
| GET    | `/health`            | Health check       |
| POST   | `/api/v1/users`      | Create a user      |
| GET    | `/api/v1/users`      | List users         |
| GET    | `/api/v1/users/:id`  | Get a user by ID   |
| PUT    | `/api/v1/users/:id`  | Update a user      |
| DELETE | `/api/v1/users/:id`  | Delete a user      |

## Configuration

Configuration is loaded via Viper from environment files under `configs/` (`local.env`, `development.env`, `test.env`, `production.env`, selected via `ENVIRONMENT`).

| Variable       | Description                          |
|----------------|---------------------------------------|
| `SERVICE_NAME` | Name of the service                   |
| `ENVIRONMENT`  | Runtime environment                   |
| `PORT`         | HTTP server port (e.g. `:8080`)       |
| `DB_HOST`      | PostgreSQL host                       |
| `DB_PORT`      | PostgreSQL port                       |
| `DB_USER`      | PostgreSQL user                       |
| `DB_PASSWORD`  | PostgreSQL password                   |
| `DB_NAME`      | PostgreSQL database name              |

## Extending the Template

To add a new domain (e.g. `product`):

1. Create `internal/domain/product/` with `entity.go`, `repository.go`, and `service.go`.
2. Implement the repository under `internal/infrastructure/persistence/postgres/`.
3. Add an HTTP handler under `internal/interfaces/http/handler/`.
4. Register the new constructors in `internal/initializers/providers/providers.go` and the routes in `internal/initializers/invokers/routes.go`.

## License

No license specified yet.
