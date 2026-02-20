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

## Run

```bash
go run .
```

## Container

```bash
podman build -f Containerfile -t go-pg-demo .
podman run --rm -e DATABASE_URL=<url> -p 8080:8080 go-pg-demo
```
