# URL Shortener — Backend

A Go REST API that shortens URLs, resolves them with a redirect, and supports optional custom aliases and expiry times.

---

## Architecture

```
Client
  │
  ▼
┌─────────────────────────────────────────────────────┐
│  Gin HTTP Server (:8080)                            │
│  ┌──────────────────────────────────────────────┐   │
│  │  Router  (API, Swagger, health check)        │   │
│  └──────────────┬───────────────────────────────┘   │
│                 │                                   │
│  ┌──────────────▼────────────────────────────────┐  │
│  │  Handler  (request binding / response shaping)│  │
│  └──────────────┬────────────────────────────────┘  │
│                 │                                   │
│  ┌──────────────▼───────────────────────────────┐   │
│  │  Service  (business logic)                   │   │
│  │  ┌─────────────┐  ┌────────┐  ┌───────────┐  │   │
│  │  │ Bloom Filter│  │ Cache  │  │ Repository│  │   │
│  │  │  (in-memory)│  │(Redis) │  │  (MySQL)  │  │   │
│  │  └─────────────┘  └────────┘  └───────────┘  │   │
│  └──────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────┘
```

### Components

| Layer | Package | Responsibility                                              |
|---|---|-------------------------------------------------------------|
| Router | `internal/router` | Gin engine, CORS, Swagger UI, health check                  |
| Handler | `internal/handler` | Bind/validate request, shape HTTP response                  |
| Service | `internal/service` | Shorten, redirect, delete business logic                    |
| Repository | `internal/repository` | Data layer                                                  |
| Cache | `internal/cache` | Cache layer for code caching                                |
| Filter | `internal/filter` | Filtering logic to reduce redis/sql call for false negatives |
| Short code | `internal/shortcode` | Base62 encoding of auto-increment ID;        |
| DB | `internal/db` | MySQL connection pool via GORM                              |

### API endpoints

| Method | Path | Description |
|---|---|---|
| `POST` | `/shorten` | Create a short URL |
| `GET` | `/:code` | Redirect to the original URL |
| `DELETE` | `/:code` | Delete a short URL |
| `GET` | `/health_check` | Health probe |
| `GET` | `/swagger/*any` | Swagger UI |

Full schema: `docs/swagger.yaml` or `/swagger/index.html` at runtime.

### Database schema

```sql
CREATE TABLE url_tab (
    id         BIGINT      NOT NULL AUTO_INCREMENT PRIMARY KEY,
    short_code VARCHAR(20) NULL UNIQUE,
    long_url   TEXT        NOT NULL,
    expires_at DATETIME,
    created_at DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### Environment variables

| Variable | Default | Description |
|---|---|---|
| `DB_HOST` | `localhost` | MySQL host |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | `root` | MySQL user |
| `DB_PASSWORD` | _(empty)_ | MySQL password |
| `DB_NAME` | `url_shortener_db` | MySQL database name |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | _(empty)_ | Redis password |
| `GIN_MODE` | `debug` | Set to `release` in production |

---

## Running locally

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose

### Start everything with Docker Compose

```bash
docker compose up --build
```

This starts three containers:

| Container | Port | Notes |
|---|---|---|
| `app` | 8080 | Go API, waits for MySQL to be healthy |
| `mysql` | 3306 | MySQL 8, initialised with `db/migrations/001_create_urls.sql` |
| `redis` | 6379 | Redis 7 |

The API is available at `http://localhost:8080`.  
Swagger UI: `http://localhost:8080/swagger/index.html`

### Run without Docker (Go 1.25+)

1. Start MySQL and Redis yourself (or reuse the compose services).
2. Export the required environment variables.
3. Run:

```bash
go run ./main.go
```

### Run tests

```bash
go test ./...
```

---

## Deployment

The service is deployed to AWS ECS Fargate (`ap-southeast-1`). The container image is stored in ECR, and runtime secrets are injected via AWS SSM Parameter Store.

To build and push the image, run:
```bash
make push
```