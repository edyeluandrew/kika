# Kika

**Different places. One movie. Together.**

Kika is a social movie-watching platform that lets people in different locations discover movies and watch them together in real time with synchronized playback, chat, and reactions.

This repository is a monorepo:

```text
apps/web          Next.js frontend (App Router, TypeScript, Tailwind)
services/api      Go Gin backend + worker
contracts/        OpenAPI, WebSocket, and error contracts
infrastructure/   Docker Compose and deployment assets
```

## Architecture (Phase 1)

```text
Next.js Web Application
        │ HTTPS
        ▼
Go Gin Backend
        │
        ├── Neon PostgreSQL (or local Postgres)
        └── In-memory room state (later phases)
```

Phase 1 focuses on foundation only:

- Monorepo layout
- Next.js + Tailwind frontend shell
- Go Gin API with `/health` and `/ready`
- Environment validation
- PostgreSQL connection via pgx
- sqlc configuration + initial migration
- Structured logging, request IDs, graceful shutdown
- Consistent API response envelope
- Docker Compose for local PostgreSQL
- Makefile + GitHub Actions CI

Phase 3 catalogue is available (`/movies`, TMDB sync). Authentication remains at `/register`, `/login`, `/account`.

## Prerequisites

- Node.js 22+
- Go 1.26+
- Docker Desktop
- Optional: [golang-migrate](https://github.com/golang-migrate/migrate), [sqlc](https://docs.sqlc.dev/)

## Quick start

Default local workflow: run Next.js and the Go API directly. Docker is optional for now.

### 1. Setup

```powershell
make setup
```

### 2. Run the web app

```powershell
make web-dev
```

Open [http://localhost:3100](http://localhost:3100).

> Note: port `3000` is often used by other local apps on this machine (e.g. Beta Tech Labs), so Kika defaults to `3100`.

Or from `apps/web`:

```powershell
npm run dev
```

### 3. Run the API (when you need backend /health)

```powershell
make api-run
```

For the API database, either:

- point `DATABASE_URL` at Neon (recommended later), or
- optionally start local Postgres with `make db-up` then `make db-migrate`

Docker Compose remains in the repo for later, but is not required for day-to-day frontend work.

## Connecting Neon

1. Create a Neon project and database.
2. Copy the connection string (use the pooled URL for the API if available).
3. Set it in `services/api/.env`:

```bash
DATABASE_URL=postgresql://USER:PASSWORD@HOST/neondb?sslmode=require
```

4. Apply migrations:

```bash
DATABASE_URL='postgresql://USER:PASSWORD@HOST/neondb?sslmode=require' make db-migrate
```

5. Start the API with the same `DATABASE_URL`.

Neon notes:

- Always keep `sslmode=require` for Neon.
- Prefer pooled connections for the HTTP API.
- WebSocket room state remains in-process until Phase 8 (Redis).

## Environment variables

### API (`services/api/.env`)

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `APP_ENV` | no | `development` | `development`, `test`, `staging`, `production` |
| `HTTP_ADDR` | no | `:8080` | HTTP listen address |
| `DATABASE_URL` | **yes** | — | PostgreSQL connection string |
| `LOG_LEVEL` | no | `info` | `debug`, `info`, `warn`, `error` |
| `SHUTDOWN_TIMEOUT` | no | `15s` | Graceful shutdown timeout |
| `DB_MAX_CONNS` | no | `10` | pgx pool max connections |
| `DB_MIN_CONNS` | no | `1` | pgx pool min connections |
| `DB_CONN_MAX_LIFETIME` | no | `30m` | Max connection lifetime |
| `DB_HEALTH_TIMEOUT` | no | `2s` | Readiness ping timeout |
| `CORS_ALLOWED_ORIGINS` | no | `http://localhost:3100` | Comma-separated origins |
| `JWT_SECRET` | **yes** | — | Min 32 characters |
| `ACCESS_TOKEN_TTL` | no | `15m` | Access token lifetime |
| `REFRESH_TOKEN_TTL` | no | `720h` | Refresh token lifetime |
| `COOKIE_SECURE` | no | `false` | Must be `true` in production |
| `COOKIE_DOMAIN` | no | empty | Optional cookie domain |
| `AUTH_RATE_LIMIT_PER_MINUTE` | no | `20` | Auth endpoint rate limit |

### Web (`apps/web/.env.local`)

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `NEXT_PUBLIC_API_BASE_URL` | no | `http://localhost:8080` | Go API base URL |

Provider API keys must never be exposed to the frontend. They will be server-side only in later phases.

## Useful commands

On this machine, `make <target>` runs `make.ps1` (PowerShell task runner). Use short targets instead of long commands:

```powershell
make help
make setup
make db-up
make db-migrate
make api-run
make web-dev
make health
make api-test
make web-lint
make ci
```

Full list: `make help`

## API response format

Success:

```json
{
  "success": true,
  "data": {},
  "error": null,
  "requestId": "req_123"
}
```

Failure:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "NOT_READY",
    "message": "Database is not ready.",
    "details": null
  },
  "requestId": "req_123"
}
```

See `contracts/` for OpenAPI, WebSocket, and error-code documentation.

## Development phases

| Phase | Focus |
| --- | --- |
| 1 | Foundation (this release) |
| 2 | Authentication |
| 3 | Catalogue + TMDB |
| 4 | YouTube ingestion + admin review |
| 5 | Watch rooms |
| 6 | Playback synchronization |
| 7 | Chat, reactions, watchlists |
| 8 | Redis scaling, metrics, tracing |

## Product rules

- Users never upload movies or paste arbitrary movie links.
- Only official APIs, SDKs, legal embeds, and approved partner feeds.
- No unofficial/pirated streaming sources.
- Go owns business logic; Next.js is the frontend client.

## License

Proprietary — all rights reserved.
