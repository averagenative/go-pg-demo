# go-pg-demo

A minimal Go HTTP service backed by PostgreSQL. Used for testing Go process injection and instrumentation with the **Dynatrace OneAgent**.

## Purpose

Provides a simple, observable workload to validate OneAgent auto-instrumentation of:
- Outbound database calls (pgx/pgxpool → PostgreSQL)
- Inbound HTTP requests
- Service detection and naming

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness check, no DB involved |
| GET | `/dbping` | Pings the pgxpool connection |
| GET | `/hit` | Inserts a row and returns ID + total count |

## Config

| Env var | Default |
|---------|---------|
| `HTTP_ADDR` | `:8080` |
| `DATABASE_URL` | `postgres://app:app@127.0.0.1:5432/appdb?sslmode=disable` |

## Deployment

### Option 1 — Docker Compose (full stack)

Brings up Postgres and the app together:

```bash
docker compose up --build
```

App will be available at `http://localhost:8080`. Postgres data is persisted in a named volume (`pgdata`). Tear everything down with:

```bash
docker compose down -v   # -v also removes the pgdata volume
```

### Option 2 — Compose for DB only, run app natively

Useful when running the app directly on the host (e.g. with OneAgent installed on the host):

```bash
docker compose up postgres -d
go run .
```

The default `DATABASE_URL` already points to `127.0.0.1:5432` with the credentials the compose Postgres uses.

### Option 3 — Container only (bring your own Postgres)

```bash
docker build -f Containerfile -t go-pg-demo .
docker run --rm \
  -e DATABASE_URL=postgres://app:app@<host>:5432/appdb?sslmode=disable \
  -p 8080:8080 \
  go-pg-demo
```

> **Podman users:** all `docker` commands above work with `podman` as a drop-in replacement.
